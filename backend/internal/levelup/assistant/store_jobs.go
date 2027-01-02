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

const (
	fieldID         = "_id"
	fieldStatus     = "status"
	fieldStep       = "step"
	fieldActiveUser = "active_user_id"
	fieldCreatedAt  = "created_at"

	fieldLeaseUntil        = "lease_until"
	fieldReapLeaseUntil    = "reap_lease_until"
	fieldPublishLeaseUntil = "publish_lease_until"

	operatorSet   = "$set"
	operatorUnset = "$unset"
	operatorInc   = "$inc"
	operatorLte   = "$lte"
)

type Completion struct {
	Result       Result
	SheetVersion int
	Spend        Spend
}

func (s *MongoStore) ClaimQueued(ctx context.Context, id string, leaseUntil time.Time) (Job, bool, error) {
	filter := bson.D{{Key: fieldID, Value: id}, {Key: fieldStatus, Value: StatusQueued}}
	update := bson.D{{Key: operatorSet, Value: bson.D{
		{Key: fieldStatus, Value: StatusRunning},
		{Key: fieldStep, Value: StepReadingSheet},
		{Key: fieldLeaseUntil, Value: leaseUntil},
	}}}
	var job Job
	err := s.jobs.FindOneAndUpdate(ctx, filter, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&job)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("claim level up job %s: %w", id, err)
	}
	return job, true, nil
}

func (s *MongoStore) SetStep(ctx context.Context, id string, step Step) error {
	update := bson.D{{Key: operatorSet, Value: bson.D{{Key: fieldStep, Value: step}}}}
	if _, err := s.jobs.UpdateOne(ctx, running(id), update); err != nil {
		return fmt.Errorf("set step of level up job %s: %w", id, err)
	}
	return nil
}

func (s *MongoStore) Complete(ctx context.Context, id string, done Completion) (bool, error) {
	set := append(bson.D{
		{Key: fieldStatus, Value: StatusSucceeded},
		{Key: "result", Value: done.Result},
		{Key: "sheet_version", Value: done.SheetVersion},
	}, spendFields(done.Spend)...)
	res, err := s.jobs.UpdateOne(ctx, running(id), closing(set))
	if err != nil {
		return false, fmt.Errorf("complete level up job %s: %w", id, err)
	}
	return res.MatchedCount == 1, nil
}

func (s *MongoStore) FailRunning(ctx context.Context, id, code string, spend Spend) (Job, bool, error) {
	set := append(bson.D{
		{Key: fieldStatus, Value: StatusFailed},
		{Key: "error_code", Value: code},
	}, spendFields(spend)...)
	var job Job
	err := s.jobs.FindOneAndUpdate(ctx, running(id), closing(set)).Decode(&job)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("fail level up job %s: %w", id, err)
	}
	return job, true, nil
}

func running(id string) bson.D {
	return bson.D{{Key: fieldID, Value: id}, {Key: fieldStatus, Value: StatusRunning}}
}

func closing(set bson.D) bson.D {
	return bson.D{
		{Key: operatorSet, Value: set},
		{Key: operatorUnset, Value: bson.D{{Key: fieldActiveUser, Value: ""}, {Key: fieldLeaseUntil, Value: ""}}},
	}
}

func spendFields(spend Spend) bson.D {
	fields := bson.D{
		{Key: "prompt_tokens", Value: spend.PromptTokens},
		{Key: "completion_tokens", Value: spend.CompletionTokens},
		{Key: "total_tokens", Value: spend.TotalTokens},
	}
	if spend.CostUSD != nil {
		fields = append(fields, bson.E{Key: "cost_usd", Value: *spend.CostUSD})
	}
	return fields
}
