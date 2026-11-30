package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const CollectionName = "campaign_chat_messages"

const (
	fieldID         = "_id"
	fieldCampaignID = "campaign_id"
	fieldCreatedAt  = "created_at"
	fieldDeleted    = "deleted"
	fieldDeletedAt  = "deleted_at"

	operatorGT  = "$gt"
	operatorGTE = "$gte"
)

type MongoStore struct {
	collection *mongo.Collection
}

func NewMongoStore(database *mongo.Database) *MongoStore {
	return &MongoStore{collection: database.Collection(CollectionName)}
}

func (s *MongoStore) Insert(ctx context.Context, message Message) error {
	if _, err := s.collection.InsertOne(ctx, message); err != nil {
		return fmt.Errorf("chat: insert message: %w", err)
	}
	return nil
}

func (s *MongoStore) Fetch(ctx context.Context, campaignID, messageID string) (Message, error) {
	var message Message
	err := s.collection.FindOne(ctx, bson.D{
		{Key: fieldID, Value: messageID},
		{Key: fieldCampaignID, Value: campaignID},
	}).Decode(&message)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Message{}, ErrMessageNotFound
	}
	if err != nil {
		return Message{}, fmt.Errorf("chat: fetch message: %w", err)
	}
	return message, nil
}

func (s *MongoStore) Delete(ctx context.Context, campaignID, messageID string, at time.Time, by string) (Message, error) {
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "text", Value: ""},
		{Key: fieldDeleted, Value: true},
		{Key: fieldDeletedAt, Value: at},
		{Key: "deleted_by", Value: by},
	}}}
	var message Message
	err := s.collection.FindOneAndUpdate(ctx, bson.D{
		{Key: fieldID, Value: messageID},
		{Key: fieldCampaignID, Value: campaignID},
		{Key: fieldDeleted, Value: false},
	}, update, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&message)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return s.Fetch(ctx, campaignID, messageID)
	}
	if err != nil {
		return Message{}, fmt.Errorf("chat: delete message: %w", err)
	}
	return message, nil
}

func (s *MongoStore) DeleteByCampaignBatch(ctx context.Context, campaignID string, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	cursor, err := s.collection.Find(ctx, bson.D{{Key: fieldCampaignID, Value: campaignID}},
		options.Find().SetProjection(bson.D{{Key: fieldID, Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return 0, fmt.Errorf("chat: find campaign messages: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	ids := make([]string, 0, limit)
	for cursor.Next(ctx) {
		var stored struct {
			ID string `bson:"_id"`
		}
		if err := cursor.Decode(&stored); err != nil {
			return 0, fmt.Errorf("chat: decode campaign message id: %w", err)
		}
		ids = append(ids, stored.ID)
	}
	if err := cursor.Err(); err != nil {
		return 0, fmt.Errorf("chat: read campaign messages: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}
	result, err := s.collection.DeleteMany(ctx, bson.D{
		{Key: fieldID, Value: bson.D{{Key: "$in", Value: ids}}},
		{Key: fieldCampaignID, Value: campaignID},
	})
	if err != nil {
		return 0, fmt.Errorf("chat: delete campaign messages: %w", err)
	}
	return int(result.DeletedCount), nil
}

func (s *MongoStore) History(ctx context.Context, campaignID string, joinedAt time.Time, before *Cursor, limit int) ([]Message, bool, error) {
	filter := bson.D{
		{Key: fieldCampaignID, Value: campaignID},
		{Key: fieldCreatedAt, Value: bson.D{{Key: operatorGTE, Value: joinedAt}}},
	}
	if before != nil {
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: fieldCreatedAt, Value: bson.D{{Key: "$lt", Value: before.CreatedAt}}}},
			bson.D{
				{Key: fieldCreatedAt, Value: before.CreatedAt},
				{Key: fieldID, Value: bson.D{{Key: "$lt", Value: before.ID}}},
			},
		}})
	}

	messages, more, err := s.find(ctx, filter, limit, bson.D{
		{Key: fieldCreatedAt, Value: -1},
		{Key: fieldID, Value: -1},
	})
	if err != nil {
		return nil, false, err
	}
	slices.Reverse(messages)
	return messages, more, nil
}

func (s *MongoStore) After(ctx context.Context, campaignID string, joinedAt time.Time, after Cursor, limit int) ([]Message, bool, error) {
	filter := bson.D{
		{Key: fieldCampaignID, Value: campaignID},
		{Key: fieldCreatedAt, Value: bson.D{{Key: operatorGTE, Value: joinedAt}}},
		{Key: "$or", Value: bson.A{
			bson.D{{Key: fieldCreatedAt, Value: bson.D{{Key: operatorGT, Value: after.CreatedAt}}}},
			bson.D{
				{Key: fieldCreatedAt, Value: after.CreatedAt},
				{Key: fieldID, Value: bson.D{{Key: operatorGT, Value: after.ID}}},
			},
		}},
	}
	return s.find(ctx, filter, limit, bson.D{
		{Key: fieldCreatedAt, Value: 1},
		{Key: fieldID, Value: 1},
	})
}

func (s *MongoStore) DeletedAfter(ctx context.Context, campaignID string, joinedAt, after time.Time, limit int) ([]Message, bool, error) {
	filter := bson.D{
		{Key: fieldCampaignID, Value: campaignID},
		{Key: fieldCreatedAt, Value: bson.D{{Key: operatorGTE, Value: joinedAt}}},
		{Key: fieldDeleted, Value: true},
		{Key: fieldDeletedAt, Value: bson.D{{Key: operatorGT, Value: after}}},
	}
	return s.find(ctx, filter, limit, bson.D{
		{Key: fieldDeletedAt, Value: 1},
		{Key: fieldID, Value: 1},
	})
}

func (s *MongoStore) find(ctx context.Context, filter bson.D, limit int, sort bson.D) ([]Message, bool, error) {
	cursor, err := s.collection.Find(ctx, filter, options.Find().
		SetSort(sort).
		SetLimit(int64(limit+1)))
	if err != nil {
		return nil, false, fmt.Errorf("chat: find messages: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	messages := make([]Message, 0, limit+1)
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, false, fmt.Errorf("chat: decode messages: %w", err)
	}
	more := len(messages) > limit
	if more {
		messages = messages[:limit]
	}
	return messages, more, nil
}
