package assistant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (s *MongoStore) ClaimUnpublished(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Job, error) {
	filter := bson.D{
		{Key: fieldStatus, Value: StatusQueued},
		{Key: fieldCreatedAt, Value: bson.D{{Key: operatorLte, Value: now.Add(-republishAge)}}},
		free(fieldPublishLeaseUntil, now),
	}
	return s.claim(ctx, filter, fieldPublishLeaseUntil, now.Add(lease), limit)
}

func (s *MongoStore) ClaimExpired(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Job, error) {
	filter := bson.D{
		{Key: fieldStatus, Value: StatusRunning},
		{Key: fieldLeaseUntil, Value: bson.D{{Key: operatorLte, Value: now}}},
		free(fieldReapLeaseUntil, now),
	}
	return s.claim(ctx, filter, fieldReapLeaseUntil, now.Add(lease), limit)
}

func free(field string, now time.Time) bson.E {
	return bson.E{Key: "$or", Value: bson.A{
		bson.D{{Key: field, Value: bson.D{{Key: "$exists", Value: false}}}},
		bson.D{{Key: field, Value: bson.D{{Key: operatorLte, Value: now}}}},
	}}
}

func (s *MongoStore) claim(ctx context.Context, filter bson.D, field string, until time.Time, limit int) ([]Job, error) {
	update := bson.D{{Key: operatorSet, Value: bson.D{{Key: field, Value: until}}}}
	var claimed []Job
	for range limit {
		var job Job
		err := s.jobs.FindOneAndUpdate(ctx, filter, update,
			options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&job)
		if errors.Is(err, mongo.ErrNoDocuments) {
			break
		}
		if err != nil {
			return claimed, fmt.Errorf("claim level up jobs: %w", err)
		}
		claimed = append(claimed, job)
	}
	return claimed, nil
}

func (s *MongoStore) ReschedulePublish(ctx context.Context, id string, nextAt time.Time) error {
	return s.reschedule(ctx, id, StatusQueued, fieldPublishLeaseUntil, "publish_attempts", nextAt)
}

func (s *MongoStore) RescheduleExpired(ctx context.Context, id string, nextAt time.Time) error {
	return s.reschedule(ctx, id, StatusRunning, fieldReapLeaseUntil, "reap_attempts", nextAt)
}

func (s *MongoStore) reschedule(ctx context.Context, id string, status Status, leaseField, attemptsField string, nextAt time.Time) error {
	filter := bson.D{{Key: fieldID, Value: id}, {Key: fieldStatus, Value: status}}
	update := bson.D{
		{Key: operatorSet, Value: bson.D{{Key: leaseField, Value: nextAt}}},
		{Key: operatorInc, Value: bson.D{{Key: attemptsField, Value: 1}}},
	}
	if _, err := s.jobs.UpdateOne(ctx, filter, update); err != nil {
		return fmt.Errorf("reschedule level up job %s: %w", id, err)
	}
	return nil
}

func (s *MongoStore) FailQueued(ctx context.Context, id, code string) (Job, bool, error) {
	return s.fail(ctx, bson.D{{Key: fieldID, Value: id}, {Key: fieldStatus, Value: StatusQueued}}, code)
}

func (s *MongoStore) FailExpired(ctx context.Context, id string, now time.Time, code string) (Job, bool, error) {
	filter := append(running(id), bson.E{Key: fieldLeaseUntil, Value: bson.D{{Key: operatorLte, Value: now}}})
	return s.fail(ctx, filter, code)
}

func (s *MongoStore) fail(ctx context.Context, filter bson.D, code string) (Job, bool, error) {
	var job Job
	err := s.jobs.FindOneAndUpdate(ctx, filter, closing(bson.D{
		{Key: fieldStatus, Value: StatusFailed},
		{Key: "error_code", Value: code},
	})).Decode(&job)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("fail level up job: %w", err)
	}
	return job, true, nil
}

func (s *MongoStore) OldestQueued(ctx context.Context) (time.Time, bool, error) {
	return s.oldest(ctx, StatusQueued)
}

func (s *MongoStore) OldestRunning(ctx context.Context) (time.Time, bool, error) {
	return s.oldest(ctx, StatusRunning)
}

func (s *MongoStore) oldest(ctx context.Context, status Status) (time.Time, bool, error) {
	var job Job
	err := s.jobs.FindOne(ctx, bson.D{{Key: fieldStatus, Value: status}},
		options.FindOne().SetSort(bson.D{{Key: fieldCreatedAt, Value: 1}})).Decode(&job)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("find oldest %s level up job: %w", status, err)
	}
	return job.CreatedAt, true, nil
}
