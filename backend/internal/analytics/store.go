package analytics

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const EventsCollection = "analytics_events"

const retentionSeconds = int32(365 * 24 * 60 * 60)

const (
	fieldID            = "_id"
	fieldType          = "type"
	fieldOccurredAt    = "occurred_at"
	fieldActorID       = "actor_id"
	fieldAggregateType = "aggregate.type"
	fieldAggregateID   = "aggregate.id"
)

type Transactor interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type MongoStore struct {
	events *mongo.Collection
	tx     Transactor
}

func NewMongoStore(database *mongo.Database, tx Transactor) *MongoStore {
	return &MongoStore{events: database.Collection(EventsCollection), tx: tx}
}

func (s *MongoStore) Insert(ctx context.Context, event Event) (bool, error) {
	_, err := s.events.InsertOne(ctx, event)
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("insert analytics event: %w", err)
	}
	return true, nil
}

func (s *MongoStore) Anonymize(ctx context.Context, userID string, event Event) (AnonymizeResult, error) {
	var result AnonymizeResult
	err := s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		actor, err := s.events.UpdateMany(txCtx,
			bson.D{{Key: fieldActorID, Value: userID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: fieldActorID, Value: nil}}}},
		)
		if err != nil {
			return fmt.Errorf("clear analytics actor: %w", err)
		}
		aggregate, err := s.events.UpdateMany(txCtx,
			bson.D{
				{Key: fieldAggregateType, Value: bson.D{{Key: "$in", Value: bson.A{AggregateTypeUser, AggregateTypeQuota}}}},
				{Key: fieldAggregateID, Value: userID},
			},
			bson.D{{Key: "$set", Value: bson.D{{Key: fieldAggregateID, Value: nil}}}},
		)
		if err != nil {
			return fmt.Errorf("clear analytics aggregate: %w", err)
		}
		result.Updated = actor.ModifiedCount + aggregate.ModifiedCount

		tombstone, err := s.events.UpdateOne(txCtx,
			bson.D{{Key: fieldID, Value: event.ID}},
			bson.D{{Key: "$setOnInsert", Value: event}},
			options.UpdateOne().SetUpsert(true),
		)
		if err != nil {
			return fmt.Errorf("insert user.deleted tombstone: %w", err)
		}
		result.Duplicate = tombstone.UpsertedCount == 0
		return nil
	})
	if err != nil {
		return AnonymizeResult{}, err
	}
	return result, nil
}

func EnsureIndexes(ctx context.Context, database *mongo.Database) error {
	events := database.Collection(EventsCollection)
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: fieldType, Value: 1}, {Key: fieldOccurredAt, Value: -1}},
			Options: options.Index().SetName("type_occurred_at"),
		},
		{
			Keys:    bson.D{{Key: fieldOccurredAt, Value: 1}},
			Options: options.Index().SetName("occurred_at_ttl").SetExpireAfterSeconds(retentionSeconds),
		},
		{
			Keys:    bson.D{{Key: fieldActorID, Value: 1}, {Key: fieldOccurredAt, Value: -1}},
			Options: options.Index().SetName("actor_id_occurred_at"),
		},
		{
			Keys:    bson.D{{Key: fieldAggregateType, Value: 1}, {Key: fieldAggregateID, Value: 1}, {Key: fieldOccurredAt, Value: -1}},
			Options: options.Index().SetName("aggregate_occurred_at"),
		},
	}
	if _, err := events.Indexes().CreateMany(ctx, models); err != nil {
		return fmt.Errorf("ensure analytics indexes: %w", err)
	}
	return nil
}
