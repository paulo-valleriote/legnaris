package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"
)

const (
	StepUpActionCancel     = "billing_cancel"
	StepUpActionRefund     = "billing_refund"
	StepUpActionAdminWrite = "admin_write"

	StepUpTokenTTL = 10 * time.Minute

	StepUpHeader = "X-Step-Up-Token"

	stepUpGrantsCollection = "step_up_grants"
)

const (
	MsgStepUpActionInvalid   = "action must be billing_cancel, billing_refund or admin_write"
	MsgStepUpAccountDeleting = "account is being deleted"
	MsgStepUpRequired        = "step-up confirmation is required"
	MsgStepUpInvalid         = "step-up confirmation is invalid"
)

const (
	stepUpTokenField    = "token_hash"
	stepUpUserIDField   = "user_id"
	stepUpActionField   = "action"
	stepUpExpiresField  = "expires_at"
	stepUpConsumedField = "consumed_at"
	stepUpCreatedField  = "created_at"
)

var (
	ErrStepUpGrantNotFound = errors.New("step-up grant not found")
	ErrStepUpGrantUnusable = errors.New("step-up grant is expired or consumed")
)

type StepUpChallenge struct {
	ChallengeID string `json:"challenge_id"`
	ExpiresIn   int    `json:"expires_in"`
	ResendAfter int    `json:"resend_after"`
	EmailMasked string `json:"email_masked"`
}

type StepUpToken struct {
	StepUpToken string `json:"step_up_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type StepUpGrant struct {
	ID         string     `bson:"_id"`
	TokenHash  string     `bson:"token_hash"`
	UserID     string     `bson:"user_id"`
	Action     string     `bson:"action"`
	ExpiresAt  time.Time  `bson:"expires_at"`
	ConsumedAt *time.Time `bson:"consumed_at"`
	CreatedAt  time.Time  `bson:"created_at"`
}

type StepUpGrantStore interface {
	Create(ctx context.Context, grant *StepUpGrant) error
	Consume(ctx context.Context, tokenHash, userID, action string, now time.Time) (*StepUpGrant, error)
}

type StepUpObserver interface {
	StepUpIssued()
	StepUpVerified(result string)
	StepUpDenied(action, reason string)
}

type noStepUpObserver struct{}

func (noStepUpObserver) StepUpIssued()               {}
func (noStepUpObserver) StepUpVerified(string)       {}
func (noStepUpObserver) StepUpDenied(string, string) {}

func ValidStepUpAction(action string) bool {
	return action == StepUpActionCancel || action == StepUpActionRefund || action == StepUpActionAdminWrite
}

type MongoStepUpGrantStore struct {
	collection *mongo.Collection
}

func NewStepUpGrantStore(db *mongo.Database) *MongoStepUpGrantStore {
	return &MongoStepUpGrantStore{
		collection: db.Collection(stepUpGrantsCollection),
	}
}

func (s *MongoStepUpGrantStore) Create(ctx context.Context, grant *StepUpGrant) error {
	if _, err := s.collection.InsertOne(ctx, grant); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrStepUpGrantUnusable
		}
		return fmt.Errorf("insert step-up grant: %w", err)
	}
	return nil
}

func (s *MongoStepUpGrantStore) Consume(ctx context.Context, tokenHash, userID, action string, now time.Time) (*StepUpGrant, error) {
	var grant StepUpGrant
	err := s.collection.FindOneAndUpdate(
		ctx,
		bson.D{
			{Key: stepUpTokenField, Value: tokenHash},
			{Key: stepUpUserIDField, Value: userID},
			{Key: stepUpActionField, Value: action},
			{Key: stepUpConsumedField, Value: nil},
			{Key: stepUpExpiresField, Value: bson.D{{Key: "$gt", Value: now}}},
		},
		bson.D{{Key: "$set", Value: bson.D{{Key: stepUpConsumedField, Value: now}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&grant)
	if err == nil {
		return &grant, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("consume step-up grant: %w", err)
	}

	var existing StepUpGrant
	err = s.collection.FindOne(ctx, bson.D{{Key: stepUpTokenField, Value: tokenHash}}).Decode(&existing)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrStepUpGrantNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("fetch step-up grant: %w", err)
	}
	if existing.UserID != userID || existing.Action != action {
		return nil, ErrStepUpGrantNotFound
	}
	return nil, ErrStepUpGrantUnusable
}

func (s *ServiceImpl) IssueStepUp(ctx context.Context, userID, action string) (*StepUpChallenge, error) {
	if !ValidStepUpAction(action) {
		return nil, apperr.NewError(apperr.CodeValidation, MsgStepUpActionInvalid, nil)
	}
	account, err := s.users.FetchByID(ctx, userID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, apperr.NewError(apperr.CodeNotFound, "user not found", err)
		}
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	if account.IsDeleting() {
		return nil, apperr.NewError(apperr.CodeForbidden, MsgStepUpAccountDeleting, nil)
	}

	issued, err := s.IssueChallenge(ctx, IssueChallengeCommand{
		UserID:  userID,
		Email:   account.Email,
		Purpose: PurposeStepUp,
		Action:  action,
	})
	if err != nil {
		return nil, err
	}
	s.stepUpObserver.StepUpIssued()
	return &StepUpChallenge{
		ChallengeID: issued.ChallengeID,
		ExpiresIn:   issued.ExpiresIn,
		ResendAfter: issued.ResendAfter,
		EmailMasked: maskEmail(account.Email),
	}, nil
}

func (s *ServiceImpl) VerifyStepUp(ctx context.Context, userID, challengeID, code string) (*StepUpToken, error) {
	claimed, err := s.consumeChallenge(ctx, challengeID, code, func(row *Challenge) bool {
		return row.Purpose == PurposeStepUp && row.UserID == userID && ValidStepUpAction(row.Action)
	})
	if err != nil {
		s.stepUpObserver.StepUpVerified("invalid")
		return nil, err
	}

	raw, hash, err := newStepUpToken()
	if err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	now := s.clock.Now()
	grantID, err := idgen.New()
	if err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	grant := &StepUpGrant{
		ID:        grantID,
		TokenHash: hash,
		UserID:    userID,
		Action:    claimed.Action,
		ExpiresAt: now.Add(StepUpTokenTTL),
		CreatedAt: now,
	}
	if err := s.stepUpGrants.Create(ctx, grant); err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	s.stepUpObserver.StepUpVerified("verified")
	s.log.Info(ctx, "step-up verified",
		logger.Attribute{Key: attrUserID, Value: userID},
		logger.Attribute{Key: "action", Value: claimed.Action},
	)
	return &StepUpToken{
		StepUpToken: raw,
		ExpiresIn:   int(StepUpTokenTTL.Seconds()),
	}, nil
}

func (s *ServiceImpl) ConsumeStepUp(ctx context.Context, userID, action, token string) error {
	if strings.TrimSpace(token) == "" {
		s.stepUpObserver.StepUpDenied(action, "missing")
		return apperr.NewError(apperr.CodeStepUpRequired, MsgStepUpRequired, nil)
	}
	if !ValidStepUpAction(action) {
		return apperr.NewError(apperr.CodeValidation, MsgStepUpActionInvalid, nil)
	}

	_, err := s.stepUpGrants.Consume(ctx, sha256Hex(token), userID, action, s.clock.Now())
	switch {
	case errors.Is(err, ErrStepUpGrantNotFound):
		s.stepUpObserver.StepUpDenied(action, "invalid")
		return apperr.NewError(apperr.CodeStepUpInvalid, MsgStepUpInvalid, nil)
	case errors.Is(err, ErrStepUpGrantUnusable):
		s.stepUpObserver.StepUpDenied(action, "unusable")
		return apperr.NewError(apperr.CodeStepUpRequired, MsgStepUpRequired, nil)
	case err != nil:
		return apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	return nil
}

func newStepUpToken() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate step-up token: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	return raw, sha256Hex(raw), nil
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
