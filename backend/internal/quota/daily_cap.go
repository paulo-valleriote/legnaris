package quota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DailyCap struct {
	rows *mongo.Collection
}

type capRow struct {
	Count int `bson:"count"`
}

func NewDailyCap(rows *mongo.Collection) DailyCap {
	return DailyCap{rows: rows}
}

func (c DailyCap) Reserve(ctx context.Context, dayUTC string, limit int, expiresAt time.Time) (int, bool, error) {
	day := bson.D{{Key: "_id", Value: dayUTC}}
	open := bson.D{{Key: operatorSet, Value: bson.D{{Key: fieldCount, Value: 0}, {Key: fieldExpiresAt, Value: expiresAt}}}}
	if _, err := c.rows.UpdateOne(ctx, day, open, options.UpdateOne().SetUpsert(true)); err != nil {
		return 0, false, fmt.Errorf("open daily cap: %w", err)
	}

	below := append(bson.D{}, day...)
	below = append(below, bson.E{Key: fieldCount, Value: bson.D{{Key: "$lt", Value: limit}}})
	var row capRow
	err := c.rows.FindOneAndUpdate(ctx, below,
		bson.D{{Key: operatorInc, Value: bson.D{{Key: fieldCount, Value: 1}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&row)
	if err == nil {
		return row.Count, true, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return 0, false, fmt.Errorf("increment daily cap: %w", err)
	}

	err = c.rows.FindOne(ctx, day).Decode(&row)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return 0, false, fmt.Errorf("read daily cap: %w", err)
	}
	return row.Count, false, nil
}
