package admin

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoAuditStore struct {
	collection *mongo.Collection
}

func NewMongoAuditStore(database *mongo.Database) *MongoAuditStore {
	return &MongoAuditStore{collection: database.Collection(auditCollection)}
}

func (s *MongoAuditStore) Insert(ctx context.Context, entry AuditEntry) error {
	if entry.Payload == nil {
		entry.Payload = map[string]any{}
	}
	if _, err := s.collection.InsertOne(ctx, entry); err != nil {
		return fmt.Errorf("insert admin audit: %w", err)
	}
	return nil
}
