package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const ProviderComp = "comp"

var (
	ErrCompNotFound   = errors.New("comp subscription not found")
	ErrLiveCompExists = errors.New("a live subscription already exists")
	ErrCompChanged    = errors.New("comp subscription changed concurrently")
)

const (
	fieldProvider         = "provider"
	fieldCurrentPeriodEnd = "current_period_end"
	fieldCreatedAt        = "created_at"
	operatorSet           = "$set"
	compExpiryNextField   = "comp_expiry_next_attempt_at"
	compExpiryDeadField   = "comp_expiry_dead"
)

func (s *MongoStore) LatestComp(ctx context.Context, userID string) (Subscription, bool, error) {
	var sub Subscription
	err := s.subscriptions.FindOne(ctx,
		bson.D{{Key: "user_id", Value: userID}, {Key: fieldProvider, Value: ProviderComp}},
		options.FindOne().SetSort(bson.D{{Key: fieldCreatedAt, Value: -1}, {Key: fieldID, Value: -1}}),
	).Decode(&sub)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Subscription{}, false, nil
	}
	if err != nil {
		return Subscription{}, false, fmt.Errorf("find latest comp: %w", err)
	}
	return sub, true, nil
}

func (s *MongoStore) InsertComp(ctx context.Context, sub Subscription) error {
	if err := s.InsertSubscription(ctx, sub); err != nil {
		if errors.Is(err, ErrLiveExists) {
			return ErrLiveCompExists
		}
		return err
	}
	return nil
}

func (s *MongoStore) CancelComp(ctx context.Context, id string, now time.Time) (bool, error) {
	res, err := s.subscriptions.UpdateOne(ctx,
		bson.D{
			{Key: fieldID, Value: id},
			{Key: fieldProvider, Value: ProviderComp},
			{Key: fieldStatus, Value: bson.D{{Key: operatorInLedger, Value: liveStatuses()}}},
		},
		bson.D{{Key: operatorSet, Value: bson.D{
			{Key: fieldStatus, Value: StatusCanceled},
			{Key: fieldUpdatedAt, Value: now.UTC()},
		}}},
	)
	if err != nil {
		return false, fmt.Errorf("cancel comp: %w", err)
	}
	return res.MatchedCount == 1, nil
}

func (s *MongoStore) ClaimExpiredComps(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Subscription, error) {
	if limit <= 0 {
		return nil, nil
	}
	claimed := make([]Subscription, 0, limit)
	for range limit {
		var sub Subscription
		err := s.subscriptions.FindOneAndUpdate(ctx,
			bson.D{
				{Key: fieldProvider, Value: ProviderComp},
				{Key: fieldStatus, Value: bson.D{{Key: operatorInLedger, Value: liveStatuses()}}},
				{Key: fieldCurrentPeriodEnd, Value: bson.D{{Key: operatorLte, Value: now}}},
				{Key: compExpiryDeadField, Value: bson.D{{Key: operatorNe, Value: true}}},
				{Key: operatorOr, Value: bson.A{
					bson.D{{Key: compExpiryNextField, Value: bson.D{{Key: "$exists", Value: false}}}},
					bson.D{{Key: compExpiryNextField, Value: bson.D{{Key: operatorLte, Value: now}}}},
				}},
			},
			bson.D{
				{Key: operatorSet, Value: bson.D{{Key: compExpiryNextField, Value: now.Add(lease)}}},
				{Key: "$inc", Value: bson.D{{Key: "comp_expiry_attempts", Value: 1}}},
			},
			options.FindOneAndUpdate().
				SetSort(bson.D{{Key: fieldCurrentPeriodEnd, Value: 1}}).
				SetReturnDocument(options.After),
		).Decode(&sub)
		if errors.Is(err, mongo.ErrNoDocuments) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("claim expired comp: %w", err)
		}
		claimed = append(claimed, sub)
	}
	return claimed, nil
}

func (s *MongoStore) CancelExpiredComp(ctx context.Context, id string, now time.Time) (bool, error) {
	res, err := s.subscriptions.UpdateOne(ctx,
		bson.D{
			{Key: fieldID, Value: id},
			{Key: fieldProvider, Value: ProviderComp},
			{Key: fieldStatus, Value: bson.D{{Key: operatorInLedger, Value: liveStatuses()}}},
			{Key: fieldCurrentPeriodEnd, Value: bson.D{{Key: operatorLte, Value: now}}},
		},
		bson.D{{Key: operatorSet, Value: bson.D{
			{Key: fieldStatus, Value: StatusCanceled},
			{Key: fieldUpdatedAt, Value: now.UTC()},
		}}},
	)
	if err != nil {
		return false, fmt.Errorf("cancel expired comp: %w", err)
	}
	return res.MatchedCount == 1, nil
}

func (s *MongoStore) RescheduleCompExpiry(ctx context.Context, id string, nextAt time.Time, reason string) error {
	_, err := s.subscriptions.UpdateOne(ctx,
		bson.D{{Key: fieldID, Value: id}},
		bson.D{{Key: operatorSet, Value: bson.D{
			{Key: compExpiryNextField, Value: nextAt},
			{Key: "comp_expiry_last_error", Value: reason},
		}}},
	)
	if err != nil {
		return fmt.Errorf("reschedule comp expiry: %w", err)
	}
	return nil
}

func (s *MongoStore) FailCompExpiry(ctx context.Context, id string, reason string) error {
	_, err := s.subscriptions.UpdateOne(ctx,
		bson.D{{Key: fieldID, Value: id}},
		bson.D{{Key: operatorSet, Value: bson.D{
			{Key: compExpiryDeadField, Value: true},
			{Key: "comp_expiry_last_error", Value: reason},
		}}},
	)
	if err != nil {
		return fmt.Errorf("fail comp expiry: %w", err)
	}
	return nil
}

func (s *MongoStore) OldestCompExpiry(ctx context.Context) (time.Time, bool, error) {
	var sub Subscription
	err := s.subscriptions.FindOne(ctx,
		bson.D{
			{Key: fieldProvider, Value: ProviderComp},
			{Key: fieldStatus, Value: bson.D{{Key: operatorInLedger, Value: liveStatuses()}}},
			{Key: compExpiryDeadField, Value: bson.D{{Key: operatorNe, Value: true}}},
		},
		options.FindOne().SetSort(bson.D{{Key: fieldCurrentPeriodEnd, Value: 1}}).SetProjection(bson.D{{Key: fieldCurrentPeriodEnd, Value: 1}}),
	).Decode(&sub)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("oldest comp expiry: %w", err)
	}
	if sub.CurrentPeriodEnd == nil {
		return time.Time{}, false, nil
	}
	return *sub.CurrentPeriodEnd, true, nil
}
