package assistant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"legnaris/backend/internal/quota"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	JobsCollection  = "level_ups"
	UsageCollection = "level_up_usage"
	capCollection   = "level_up_cap"

	fieldUserID   = "user_id"
	fieldRequests = "requests"
	fieldStarts   = "starts"
)

type Usage struct {
	Requests int `bson:"requests"`
	Starts   int `bson:"starts"`
}

type Refusal string

const (
	Allowed           Refusal = ""
	RequestsExhausted Refusal = "requests"
	StartsExhausted   Refusal = "starts"
)

type MongoStore struct {
	jobs  *mongo.Collection
	usage *mongo.Collection
	cap   quota.DailyCap
}

func NewMongoStore(db *mongo.Database) *MongoStore {
	return &MongoStore{
		jobs:  db.Collection(JobsCollection),
		usage: db.Collection(UsageCollection),
		cap:   quota.NewDailyCap(db.Collection(capCollection)),
	}
}

func (s *MongoStore) Insert(ctx context.Context, job Job) error {
	if _, err := s.jobs.InsertOne(ctx, job); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrActiveExists
		}
		return fmt.Errorf("insert level up job: %w", err)
	}
	return nil
}

func (s *MongoStore) HasOpen(ctx context.Context, userID string) (bool, error) {
	count, err := s.jobs.CountDocuments(ctx, bson.D{{Key: fieldActiveUser, Value: userID}}, options.Count().SetLimit(1))
	if err != nil {
		return false, fmt.Errorf("find open level up job: %w", err)
	}
	return count > 0, nil
}

func (s *MongoStore) FindOwned(ctx context.Context, userID, id string) (Job, error) {
	var job Job
	err := s.jobs.FindOne(ctx, bson.D{{Key: fieldID, Value: id}, {Key: fieldUserID, Value: userID}}).Decode(&job)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Job{}, ErrNotFound
	}
	if err != nil {
		return Job{}, fmt.Errorf("find level up job: %w", err)
	}
	return job, nil
}

func (s *MongoStore) ReserveDaily(ctx context.Context, userID, dayUTC string, expiresAt time.Time) (Refusal, error) {
	key := usageKey(userID, dayUTC)
	open := bson.D{{Key: "$setOnInsert", Value: bson.D{
		{Key: fieldRequests, Value: 0},
		{Key: fieldStarts, Value: 0},
		{Key: "expires_at", Value: expiresAt},
	}}}
	if _, err := s.usage.UpdateOne(ctx, key, open, options.UpdateOne().SetUpsert(true)); err != nil {
		return Allowed, fmt.Errorf("open level up usage: %w", err)
	}

	below := append(usageKey(userID, dayUTC),
		bson.E{Key: fieldRequests, Value: bson.D{{Key: "$lt", Value: DailyRequests}}},
		bson.E{Key: fieldStarts, Value: bson.D{{Key: "$lt", Value: DailyStarts}}})
	res, err := s.usage.UpdateOne(ctx, below, bson.D{{Key: "$inc", Value: bson.D{{Key: fieldRequests, Value: 1}, {Key: fieldStarts, Value: 1}}}})
	if err != nil {
		return Allowed, fmt.Errorf("reserve level up usage: %w", err)
	}
	if res.MatchedCount == 1 {
		return Allowed, nil
	}

	var row struct {
		Starts int `bson:"starts"`
	}
	if err := s.usage.FindOne(ctx, key).Decode(&row); err != nil {
		return Allowed, fmt.Errorf("read level up usage: %w", err)
	}
	if row.Starts >= DailyStarts {
		return StartsExhausted, nil
	}
	return RequestsExhausted, nil
}

func (s *MongoStore) RefundDaily(ctx context.Context, userID, dayUTC string) error {
	filter := append(usageKey(userID, dayUTC), bson.E{Key: fieldRequests, Value: bson.D{{Key: "$gt", Value: 0}}})
	if _, err := s.usage.UpdateOne(ctx, filter, bson.D{{Key: "$inc", Value: bson.D{{Key: fieldRequests, Value: -1}}}}); err != nil {
		return fmt.Errorf("refund level up usage: %w", err)
	}
	return nil
}

func (s *MongoStore) DailyUsage(ctx context.Context, userID, dayUTC string) (Usage, error) {
	var usage Usage
	err := s.usage.FindOne(ctx, usageKey(userID, dayUTC)).Decode(&usage)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return Usage{}, fmt.Errorf("read level up usage: %w", err)
	}
	return usage, nil
}

func (s *MongoStore) DeleteDaily(ctx context.Context, userID, dayUTC string) error {
	if _, err := s.usage.DeleteOne(ctx, usageKey(userID, dayUTC)); err != nil {
		return fmt.Errorf("delete level up usage: %w", err)
	}
	return nil
}

func (s *MongoStore) RemoveByUserID(ctx context.Context, userID string) error {
	open := bson.D{
		{Key: fieldUserID, Value: userID},
		{Key: fieldStatus, Value: bson.D{{Key: "$in", Value: bson.A{StatusQueued, StatusRunning}}}},
	}
	var job Job
	err := s.jobs.FindOneAndDelete(ctx, open).Decode(&job)
	switch {
	case err == nil:
		if err := s.RefundDaily(ctx, userID, job.DayUTC); err != nil {
			return err
		}
	case !errors.Is(err, mongo.ErrNoDocuments):
		return fmt.Errorf("remove open level up job: %w", err)
	}
	if _, err := s.jobs.DeleteMany(ctx, bson.D{{Key: fieldUserID, Value: userID}}); err != nil {
		return fmt.Errorf("remove level up jobs: %w", err)
	}
	return nil
}

func (s *MongoStore) ReserveCap(ctx context.Context, dayUTC string, limit int, expiresAt time.Time) (int, bool, error) {
	return s.cap.Reserve(ctx, dayUTC, limit, expiresAt)
}

func usageKey(userID, dayUTC string) bson.D {
	return bson.D{{Key: fieldUserID, Value: userID}, {Key: "day_utc", Value: dayUTC}}
}
