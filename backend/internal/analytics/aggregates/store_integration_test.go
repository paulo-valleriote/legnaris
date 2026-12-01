package aggregates_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/analytics/aggregates"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	fixedTestNow = time.Date(2026, 11, 30, 12, 0, 0, 123456789, time.UTC)
	uuidPattern  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	labelPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	datePattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

type fixture struct {
	db  *mongo.Database
	ctx context.Context
	now time.Time
}

func testID(number int) string {
	return fmt.Sprintf("0190a1b2-0000-7000-8000-%012d", number)
}

func insertUser(t *testing.T, f fixture, number int, plan string, created time.Time, status string) string {
	t.Helper()
	id := testID(number)
	document := bson.D{
		{Key: "_id", Value: id},
		{Key: "email", Value: fmt.Sprintf("secret-%d@example.com", number)},
		{Key: "username", Value: fmt.Sprintf("secret-user-%d", number)},
		{Key: "plan", Value: plan},
		{Key: "created_at", Value: created},
	}
	if status != "" {
		document = append(document, bson.E{Key: "status", Value: status})
	}
	_, err := f.db.Collection("users").InsertOne(f.ctx, document)
	require.NoError(t, err)
	return id
}

func insertSheet(t *testing.T, f fixture, number int, owner, template string, created time.Time) {
	t.Helper()
	_, err := f.db.Collection("sheets").InsertOne(f.ctx, bson.D{
		{Key: "_id", Value: testID(number)},
		{Key: "owner_id", Value: owner},
		{Key: "template_id", Value: template},
		{Key: "name", Value: fmt.Sprintf("Secret Sheet %d", number)},
		{Key: "created_at", Value: created},
	})
	require.NoError(t, err)
}

func insertEvent(t *testing.T, f fixture, number int, eventType string, actor string, occurred time.Time, data bson.D) {
	t.Helper()
	var actorValue any
	if actor != "" {
		actorValue = actor
	}
	_, err := f.db.Collection("analytics_events").InsertOne(f.ctx, bson.D{
		{Key: "_id", Value: testID(number)},
		{Key: "type", Value: eventType},
		{Key: "occurred_at", Value: occurred},
		{Key: "actor_id", Value: actorValue},
		{Key: "data", Value: data},
	})
	require.NoError(t, err)
}

func insertCampaign(t *testing.T, f fixture, number int, status string, created time.Time, members []bson.D) {
	t.Helper()
	_, err := f.db.Collection("campaigns").InsertOne(f.ctx, bson.D{
		{Key: "_id", Value: testID(number)},
		{Key: "name", Value: fmt.Sprintf("Secret Campaign %d", number)},
		{Key: "status", Value: status},
		{Key: "created_at", Value: created},
		{Key: "members", Value: members},
	})
	require.NoError(t, err)
}

func member(id string, joined time.Time) bson.D {
	return bson.D{{Key: "user_id", Value: id}, {Key: "joined_at", Value: joined}}
}

func insertChat(t *testing.T, f fixture, number int, campaign, author string, created time.Time, deleted bool) {
	t.Helper()
	_, err := f.db.Collection("campaign_chat_messages").InsertOne(f.ctx, bson.D{
		{Key: "_id", Value: testID(number)},
		{Key: "campaign_id", Value: campaign},
		{Key: "author_id", Value: author},
		{Key: "author_username", Value: "secret-chat-user"},
		{Key: "text", Value: "secret message text"},
		{Key: "created_at", Value: created},
		{Key: "deleted", Value: deleted},
	})
	require.NoError(t, err)
}

func setupActivation(t *testing.T, f fixture) {
	t.Helper()
	number := 1
	for index := 0; index < 5; index++ {
		id := insertUser(t, f, number, "free", f.now.Add(-52*time.Hour), "")
		insertSheet(t, f, number, id, "fifth_character_v1", f.now.Add(-51*time.Hour))
		number++
	}
	for index := 0; index < 2; index++ {
		id := insertUser(t, f, number, "free", f.now.Add(-52*time.Hour), "")
		insertSheet(t, f, number, id, "other_v1", f.now.Add(-28*time.Hour+30*time.Hour))
		number++
	}
	for index := 0; index < 2; index++ {
		id := insertUser(t, f, number, "free", f.now.Add(-53*time.Hour), "")
		insertSheet(t, f, number, id, "rare_v1", f.now.Add(-52*time.Hour))
		number++
	}
	for index := 0; index < 5; index++ {
		id := insertUser(t, f, number, "paid", f.now.Add(-51*time.Hour), "")
		insertSheet(t, f, number, id, "fifth_character_v1", f.now.Add(-50*time.Hour))
		number++
	}
	insertUser(t, f, number, "paid", f.now.Add(-51*time.Hour), "")
	number++
	insertUser(t, f, number, "free", f.now.Add(-50*time.Hour), "deleting")
	number++
	id := insertUser(t, f, number, "free", f.now.Add(-72*time.Hour), "")
	insertSheet(t, f, number, id, "fifth_character_v1", f.now.Add(-71*time.Hour))
	number++
	id = insertUser(t, f, number, "free", f.now.Add(-20*24*time.Hour), "")
	insertSheet(t, f, number, id, "fifth_character_v1", f.now.Add(-20*24*time.Hour+time.Hour))
}

func assertActivation24h(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.ActivationResponse)
	require.True(t, ok)
	assert.Equal(t, int64(15), response.Total.Accounts)
	assert.Equal(t, int64(12), response.Total.Activated)
	assert.InDelta(t, 0.8, response.Total.Rate, 0.0001)
	require.Len(t, response.Plans, 2)
	assert.Equal(t, int64(9), response.Plans[0].Accounts)
	assert.Equal(t, int64(7), response.Plans[0].Activated)
	assert.Equal(t, int64(6), response.Plans[1].Accounts)
	assert.Equal(t, int64(5), response.Plans[1].Activated)
	require.Len(t, response.Templates, 1)
	assert.Equal(t, "fifth_character_v1", response.Templates[0].TemplateID)
	assert.Equal(t, int64(15), response.Templates[0].Accounts)
	assert.Equal(t, int64(10), response.Templates[0].Activated)
	assert.InDelta(t, 10.0/15.0, response.Templates[0].Rate, 0.0001)

	require.Len(t, response.Days, 1)
	day := response.Days[0]
	assert.Equal(t, "2026-11-28", day.Day)
	assert.Equal(t, int64(15), day.Accounts)
	assert.Equal(t, int64(12), day.Activated)
	assert.InDelta(t, 0.8, day.Rate, 0.0001)
	require.Len(t, day.Plans, 2)
	assert.Equal(t, "free", day.Plans[0].Plan)
	assert.Equal(t, int64(9), day.Plans[0].Accounts)
	assert.Equal(t, int64(7), day.Plans[0].Activated)
	assert.Equal(t, "paid", day.Plans[1].Plan)
	assert.Equal(t, int64(6), day.Plans[1].Accounts)
	assert.Equal(t, int64(5), day.Plans[1].Activated)
	require.Len(t, day.Templates, 1)
	assert.Equal(t, "fifth_character_v1", day.Templates[0].TemplateID)
	assert.Equal(t, int64(15), day.Templates[0].Accounts)
	assert.Equal(t, int64(10), day.Templates[0].Activated)
}

func assertActivation7d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.ActivationResponse)
	require.True(t, ok)
	assert.Equal(t, int64(16), response.Total.Accounts)
	assert.Equal(t, int64(13), response.Total.Activated)
	require.Len(t, response.Plans, 2)
	assert.Equal(t, int64(10), response.Plans[0].Accounts)
	assert.Equal(t, int64(8), response.Plans[0].Activated)
	require.Len(t, response.Templates, 1)
	assert.Equal(t, int64(11), response.Templates[0].Activated)
	require.Len(t, response.Days, 1)
	assert.Equal(t, "2026-11-28", response.Days[0].Day)
	assert.Equal(t, int64(15), response.Days[0].Accounts)
	assert.Equal(t, int64(12), response.Days[0].Activated)
}

func assertActivation28dPlan(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.ActivationResponse)
	require.True(t, ok)
	assert.Equal(t, int64(6), response.Total.Accounts)
	assert.Equal(t, int64(5), response.Total.Activated)
	require.Len(t, response.Plans, 1)
	assert.Equal(t, "paid", response.Plans[0].Plan)
}

func setupAdoption(t *testing.T, f fixture) {
	t.Helper()
	number := 1
	for index := 0; index < 6; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.accepted", actor, f.now.Add(-2*time.Hour), bson.D{})
		number++
	}
	expired := testID(1)
	insertEvent(t, f, number, "generation.accepted", expired, f.now.Add(-90*time.Minute), bson.D{})
	number++
	for index := 0; index < 5; index++ {
		actor := insertUser(t, f, number, "paid", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.accepted", actor, f.now.Add(-3*time.Hour), bson.D{})
		number++
	}
	for index := 0; index < 2; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.accepted", actor, f.now.Add(-10*24*time.Hour), bson.D{})
		number++
	}
	actor := insertUser(t, f, number, "paid", f.now.Add(-30*24*time.Hour), "")
	insertEvent(t, f, number, "generation.accepted", actor, f.now.Add(-20*24*time.Hour), bson.D{})
	number++
	insertEvent(t, f, number, "generation.accepted", "", f.now.Add(-time.Hour), bson.D{})
}

func assertAdoption7d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.AdoptionResponse)
	require.True(t, ok)
	assert.Equal(t, int64(11), response.Total.Accounts)
	require.Len(t, response.Plans, 2)
	assert.Equal(t, "free", response.Plans[0].Plan)
	assert.Equal(t, int64(6), response.Plans[0].Accounts)
	assert.Equal(t, "paid", response.Plans[1].Plan)
	assert.Equal(t, int64(5), response.Plans[1].Accounts)
}

func assertAdoption28dFree(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.AdoptionResponse)
	require.True(t, ok)
	assert.Equal(t, int64(8), response.Total.Accounts)
	require.Len(t, response.Plans, 1)
	assert.Equal(t, "free", response.Plans[0].Plan)
}

func setupGeneration(t *testing.T, f fixture) {
	t.Helper()
	number := 1
	for index := 0; index < 8; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.succeeded", actor, f.now.Add(-2*time.Hour), bson.D{})
		number++
	}
	for index := 0; index < 5; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.failed", actor, f.now.Add(-2*time.Hour), bson.D{{Key: "error_code", Value: "provider_unavailable"}})
		number++
	}
	for index := 0; index < 5; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.failed", actor, f.now.Add(-2*time.Hour), bson.D{{Key: "error_code", Value: "invalid_output"}})
		number++
	}
	for index := 0; index < 2; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.failed", actor, f.now.Add(-2*time.Hour), bson.D{{Key: "error_code", Value: "template_unavailable"}})
		number++
	}
	insertEvent(t, f, number, "generation.failed", "", f.now.Add(-90*time.Minute), bson.D{{Key: "error_code", Value: "provider_unavailable"}})
	number++
	for index := 0; index < 4; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-30*24*time.Hour), "")
		insertEvent(t, f, number, "generation.succeeded", actor, f.now.Add(-10*24*time.Hour), bson.D{})
		number++
	}
}

func assertGeneration7d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.GenerationResponse)
	require.True(t, ok)
	assert.Equal(t, int64(8), response.Total.Succeeded)
	assert.Equal(t, int64(13), response.Total.Failed)
	assert.InDelta(t, 8.0/21.0, response.Total.Rate, 0.0001)
	require.Len(t, response.Errors, 2)
	assert.Equal(t, "invalid_output", response.Errors[0].ErrorCode)
	assert.Equal(t, int64(5), response.Errors[0].Accounts)
	assert.Equal(t, "provider_unavailable", response.Errors[1].ErrorCode)
	assert.Equal(t, int64(5), response.Errors[1].Accounts)

	require.Len(t, response.Days, 1)
	day := response.Days[0]
	assert.Equal(t, "2026-11-30", day.Day)
	assert.Equal(t, int64(8), day.Succeeded)
	assert.Equal(t, int64(13), day.Failed)
	assert.InDelta(t, 8.0/21.0, day.Rate, 0.0001)
	require.Len(t, day.Errors, 2)
	assert.Equal(t, "invalid_output", day.Errors[0].ErrorCode)
	assert.Equal(t, int64(5), day.Errors[0].Accounts)
	assert.Equal(t, "provider_unavailable", day.Errors[1].ErrorCode)
	assert.Equal(t, int64(5), day.Errors[1].Accounts)
}

func assertGeneration28d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.GenerationResponse)
	require.True(t, ok)
	assert.Equal(t, int64(12), response.Total.Succeeded)
	assert.Equal(t, int64(13), response.Total.Failed)
	require.Len(t, response.Errors, 2)
}

func setupQuota(t *testing.T, f fixture) {
	t.Helper()
	number := 1
	day := f.now.Add(-48 * time.Hour)
	for index := 0; index < 6; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-60*24*time.Hour), "")
		insertEvent(t, f, number, "quota.exhausted", actor, day, bson.D{{Key: "quota_kind", Value: "generation_daily"}})
		insertEvent(t, f, number+1000, "generation.accepted", actor, day, bson.D{})
		number++
	}
	for index := 0; index < 5; index++ {
		actor := insertUser(t, f, number, "paid", f.now.Add(-60*24*time.Hour), "")
		insertEvent(t, f, number, "quota.exhausted", actor, day.Add(time.Hour), bson.D{{Key: "quota_kind", Value: "generation_daily"}})
		insertEvent(t, f, number+1000, "generation.succeeded", actor, day, bson.D{})
		number++
	}
	for index := 0; index < 2; index++ {
		actor := testID(index + 1)
		insertEvent(t, f, number, "quota.exhausted", actor, f.now.Add(-24*time.Hour), bson.D{{Key: "quota_kind", Value: "generation_daily"}})
		number++
	}
	for index := 0; index < 3; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-60*24*time.Hour), "")
		insertEvent(t, f, number, "quota.exhausted", actor, day, bson.D{{Key: "quota_kind", Value: "sheet_limit"}})
		number++
	}
	insertEvent(t, f, number, "quota.exhausted", "", day, bson.D{{Key: "quota_kind", Value: "generation_daily"}})
	number++
	for index := 0; index < 2; index++ {
		actor := insertUser(t, f, number, "free", f.now.Add(-60*24*time.Hour), "")
		insertEvent(t, f, number, "generation.accepted", actor, day, bson.D{})
		number++
	}
}

func assertQuota7d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.QuotaResponse)
	require.True(t, ok)
	assert.Equal(t, int64(11), response.Total.Accounts)
	assert.Equal(t, int64(13), response.Total.GenerationAccounts)
	assert.InDelta(t, 11.0/13.0, response.Total.Rate, 0.0001)
	require.Len(t, response.Days, 2)
	assert.Equal(t, "free", response.Days[0].Plan)
	assert.Equal(t, int64(6), response.Days[0].Accounts)
	assert.Equal(t, "paid", response.Days[1].Plan)
	assert.Equal(t, int64(5), response.Days[1].Accounts)
}

func assertQuotaPlan(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.QuotaResponse)
	require.True(t, ok)
	assert.Equal(t, int64(5), response.Total.Accounts)
	assert.Equal(t, int64(5), response.Total.GenerationAccounts)
	assert.InDelta(t, 1.0, response.Total.Rate, 0.0001)
	require.Len(t, response.Days, 1)
	assert.Equal(t, "paid", response.Days[0].Plan)
}

func setupRetention(t *testing.T, f fixture) {
	t.Helper()
	cohortA := time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC)
	number := 1
	for index := 0; index < 5; index++ {
		actor := insertUser(t, f, number, "free", cohortA, "")
		insertEvent(t, f, number, "generation.accepted", actor, cohortA, bson.D{})
		number++
	}
	for index := 0; index < 2; index++ {
		insertEvent(t, f, number, "generation.succeeded", testID(index+1), cohortA.AddDate(0, 0, 1), bson.D{})
		number++
	}
	insertEvent(t, f, number, "generation.succeeded", testID(3), cohortA.AddDate(0, 0, 7), bson.D{})
	number++
	insertEvent(t, f, number, "generation.succeeded", testID(4), cohortA.AddDate(0, 0, 28), bson.D{})
	number++

	cohortB := time.Date(2026, 10, 12, 11, 0, 0, 0, time.UTC)
	for index := 0; index < 4; index++ {
		actor := insertUser(t, f, number, "free", cohortB, "")
		insertEvent(t, f, number, "generation.accepted", actor, cohortB, bson.D{})
		number++
	}

	cohortC := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	for index := 0; index < 5; index++ {
		actor := insertUser(t, f, number, "paid", cohortC, "")
		insertEvent(t, f, number, "generation.accepted", actor, cohortC, bson.D{})
		number++
	}
}

func assertRetention(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.RetentionResponse)
	require.True(t, ok)
	require.Len(t, response.Cohorts, 1)
	cohort := response.Cohorts[0]
	assert.Equal(t, "2026-10-05", cohort.Week)
	assert.Equal(t, int64(5), cohort.Accounts)
	assert.InDelta(t, 0.4, cohort.D1, 0.0001)
	assert.InDelta(t, 0.2, cohort.D7, 0.0001)
	assert.InDelta(t, 0.2, cohort.D28, 0.0001)
}

func TestIntegration_RetentionWaitsForTheWholeCohortWindow(t *testing.T) {
	db := dbtest.Database(t)
	f := fixture{db: db, ctx: context.Background(), now: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}
	store := aggregates.NewMongoStore(db)

	number := 1
	monday := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
	for index := 0; index < 4; index++ {
		actor := testID(number)
		insertEvent(t, f, number, "generation.succeeded", actor, monday, bson.D{})
		number++
		insertEvent(t, f, number, "generation.succeeded", actor, monday.AddDate(0, 0, 1), bson.D{})
		number++
		insertEvent(t, f, number, "generation.succeeded", actor, monday.AddDate(0, 0, 7), bson.D{})
		number++
		insertEvent(t, f, number, "generation.succeeded", actor, monday.AddDate(0, 0, 28), bson.D{})
		number++
	}
	sunday := time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC)
	actor := testID(number)
	insertEvent(t, f, number, "generation.succeeded", actor, sunday, bson.D{})
	number++
	insertEvent(t, f, number, "generation.succeeded", actor, sunday.AddDate(0, 0, 1), bson.D{})
	number++
	insertEvent(t, f, number, "generation.succeeded", actor, sunday.AddDate(0, 0, 7), bson.D{})
	number++
	insertEvent(t, f, number, "generation.succeeded", actor, sunday.AddDate(0, 0, 28), bson.D{})

	query := func(now time.Time) aggregates.RetentionResponse {
		t.Helper()
		result, err := store.Query(context.Background(), aggregates.Request{
			Question: aggregates.QuestionRetention,
			Window:   aggregates.WindowRetention,
			Now:      now,
		})
		require.NoError(t, err)
		response, ok := result.(aggregates.RetentionResponse)
		require.True(t, ok)
		return response
	}

	before := query(time.Date(2026, 12, 6, 23, 59, 0, 0, time.UTC))
	assert.Empty(t, before.Cohorts)

	atBoundary := query(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	require.Len(t, atBoundary.Cohorts, 1)
	assert.Equal(t, "2026-11-02", atBoundary.Cohorts[0].Week)
	assert.Equal(t, int64(5), atBoundary.Cohorts[0].Accounts)
	assert.InDelta(t, 1.0, atBoundary.Cohorts[0].D1, 0.0001)
	assert.InDelta(t, 1.0, atBoundary.Cohorts[0].D7, 0.0001)
	assert.InDelta(t, 1.0, atBoundary.Cohorts[0].D28, 0.0001)
}

func setupCampaign(t *testing.T, f fixture) {
	t.Helper()
	members := make([]bson.D, 0, 6)
	for index := 1; index <= 6; index++ {
		actor := insertUser(t, f, index, "free", f.now.Add(-60*24*time.Hour), "")
		members = append(members, member(actor, f.now.Add(-35*24*time.Hour)))
	}
	insertCampaign(t, f, 100, "active", f.now.Add(-60*24*time.Hour), members)

	deletedMembers := make([]bson.D, 0, 10)
	for index := 20; index < 30; index++ {
		deletedMembers = append(deletedMembers, member(testID(index), f.now.Add(-35*24*time.Hour)))
	}
	insertCampaign(t, f, 101, "deleting", f.now.Add(-60*24*time.Hour), deletedMembers)
	insertCampaign(t, f, 102, "deletion_dead", f.now.Add(-60*24*time.Hour), deletedMembers)

	number := 200
	for index := 1; index <= 5; index++ {
		insertChat(t, f, number, testID(100), testID(index), f.now.Add(-time.Duration(index)*time.Hour), false)
		number++
	}
	insertChat(t, f, number, testID(100), testID(6), f.now.Add(-2*time.Hour), true)
	number++
	insertChat(t, f, number, testID(100), testID(1), f.now.Add(-17*24*time.Hour), false)
	number++
	insertChat(t, f, number, testID(100), testID(2), f.now.Add(-16*24*time.Hour), false)
	number++
	insertChat(t, f, number, testID(101), testID(6), f.now.Add(-2*time.Hour), false)
}

func assertCampaign7d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.CampaignResponse)
	require.True(t, ok)
	assert.Equal(t, int64(6), response.Total.CampaignAccounts)
	assert.Equal(t, int64(5), response.Total.ChatAccounts)
	require.NotNil(t, response.Total.Rate)
	assert.InDelta(t, 5.0/6.0, *response.Total.Rate, 0.0001)
	require.Len(t, response.Weeks, 1)
	assert.Equal(t, int64(6), *response.Weeks[0].CampaignAccounts)
	assert.Equal(t, int64(5), *response.Weeks[0].ChatAccounts)
}

func assertCampaign28d(t *testing.T, result any) {
	t.Helper()
	response, ok := result.(aggregates.CampaignResponse)
	require.True(t, ok)
	assert.Equal(t, int64(5), response.Total.ChatAccounts)
	require.Len(t, response.Weeks, 4)
	for _, week := range response.Weeks {
		require.NotNil(t, week.CampaignAccounts)
		assert.Equal(t, int64(6), *week.CampaignAccounts)
	}
	assert.NotNil(t, response.Weeks[3].ChatAccounts)
	assert.Equal(t, int64(5), *response.Weeks[3].ChatAccounts)
	assert.Nil(t, response.Weeks[1].ChatAccounts)
}

func TestIntegration_StoreQuestions(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*testing.T, fixture)
		request aggregates.Request
		assert  func(*testing.T, any)
	}{
		{name: "Happy path: Q1 activation over 24h keeps the total and suppresses the rare template", setup: setupActivation, request: aggregates.Request{Question: aggregates.QuestionActivation, Window: aggregates.Window24h, Now: fixedTestNow}, assert: assertActivation24h},
		{name: "Happy path: Q1 activation over 7d widens the cohort", setup: setupActivation, request: aggregates.Request{Question: aggregates.QuestionActivation, Window: aggregates.Window7d, Now: fixedTestNow}, assert: assertActivation7d},
		{name: "Happy path: Q1 activation filters by plan", setup: setupActivation, request: aggregates.Request{Question: aggregates.QuestionActivation, Window: aggregates.Window28d, Plan: "paid", Now: fixedTestNow}, assert: assertActivation28dPlan},
		{name: "Happy path: Q2 adoption counts distinct accounts and ignores repeats", setup: setupAdoption, request: aggregates.Request{Question: aggregates.QuestionAdoption, Window: aggregates.Window7d, Now: fixedTestNow}, assert: assertAdoption7d},
		{name: "Happy path: Q2 adoption over 28d filters free", setup: setupAdoption, request: aggregates.Request{Question: aggregates.QuestionAdoption, Window: aggregates.Window28d, Plan: "free", Now: fixedTestNow}, assert: assertAdoption28dFree},
		{name: "Happy path: Q3 generation reports terminal outcomes and suppresses a small error code", setup: setupGeneration, request: aggregates.Request{Question: aggregates.QuestionGeneration, Window: aggregates.Window7d, Now: fixedTestNow}, assert: assertGeneration7d},
		{name: "Happy path: Q3 generation over 28d includes older successes", setup: setupGeneration, request: aggregates.Request{Question: aggregates.QuestionGeneration, Window: aggregates.Window28d, Now: fixedTestNow}, assert: assertGeneration28d},
		{name: "Happy path: Q4 quota is grouped by day and plan", setup: setupQuota, request: aggregates.Request{Question: aggregates.QuestionQuota, Window: aggregates.Window7d, Now: fixedTestNow}, assert: assertQuota7d},
		{name: "Happy path: Q4 quota filters by plan and uses the same plan denominator", setup: setupQuota, request: aggregates.Request{Question: aggregates.QuestionQuota, Window: aggregates.Window7d, Plan: "paid", Now: fixedTestNow}, assert: assertQuotaPlan},
		{name: "Happy path: Q5 retention shows only complete cohorts with at least five accounts", setup: setupRetention, request: aggregates.Request{Question: aggregates.QuestionRetention, Window: aggregates.WindowRetention, Now: fixedTestNow}, assert: assertRetention},
		{name: "Happy path: Q6 campaign counts weekly active members and chat authors", setup: setupCampaign, request: aggregates.Request{Question: aggregates.QuestionCampaign, Window: aggregates.Window7d, Now: fixedTestNow}, assert: assertCampaign7d},
		{name: "Happy path: Q6 campaign over 28d returns four buckets and suppresses a small chat cell", setup: setupCampaign, request: aggregates.Request{Question: aggregates.QuestionCampaign, Window: aggregates.Window28d, Now: fixedTestNow}, assert: assertCampaign28d},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := dbtest.Database(t)
			f := fixture{db: db, ctx: context.Background(), now: fixedTestNow}
			test.setup(t, f)
			store := aggregates.NewMongoStore(db)
			result, err := store.Query(f.ctx, test.request)
			require.NoError(t, err)
			test.assert(t, result)
		})
	}
}

func TestIntegration_Suppression(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*testing.T, fixture)
		request aggregates.Request
		assert  func(*testing.T, any)
	}{
		{
			name: "Happy path: a plan below five accounts is absent while the total stays",
			setup: func(t *testing.T, f fixture) {
				t.Helper()
				for index := 1; index <= 6; index++ {
					actor := insertUser(t, f, index, "free", f.now.Add(-time.Hour), "")
					insertEvent(t, f, index, "generation.accepted", actor, f.now.Add(-time.Hour), bson.D{})
				}
				for index := 7; index <= 9; index++ {
					actor := insertUser(t, f, index, "paid", f.now.Add(-time.Hour), "")
					insertEvent(t, f, index, "generation.accepted", actor, f.now.Add(-time.Hour), bson.D{})
				}
			},
			request: aggregates.Request{Question: aggregates.QuestionAdoption, Window: aggregates.Window7d, Now: fixedTestNow},
			assert: func(t *testing.T, result any) {
				t.Helper()
				response, ok := result.(aggregates.AdoptionResponse)
				require.True(t, ok)
				assert.Equal(t, int64(9), response.Total.Accounts)
				require.Len(t, response.Plans, 1)
				assert.Equal(t, "free", response.Plans[0].Plan)
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := dbtest.Database(t)
			f := fixture{db: db, ctx: context.Background(), now: fixedTestNow}
			test.setup(t, f)
			result, err := aggregates.NewMongoStore(db).Query(f.ctx, test.request)
			require.NoError(t, err)
			test.assert(t, result)
		})
	}
}

func TestIntegration_ActivationOnlyClosedCohorts(t *testing.T) {
	db := dbtest.Database(t)
	now := time.Date(2026, 11, 30, 0, 30, 0, 123456789, time.UTC)
	f := fixture{db: db, ctx: context.Background(), now: now}

	closed := time.Date(2026, 11, 28, 20, 0, 0, 123456789, time.UTC)
	for index := 1; index <= 5; index++ {
		id := insertUser(t, f, index, "free", closed, "")
		insertSheet(t, f, index, id, "fifth_character_v1", closed.Add(time.Hour))
	}
	open := time.Date(2026, 11, 29, 20, 0, 0, 123456789, time.UTC)
	id := insertUser(t, f, 6, "free", open, "")
	insertSheet(t, f, 6, id, "fifth_character_v1", open.Add(time.Hour))

	result, err := aggregates.NewMongoStore(db).Query(context.Background(), aggregates.Request{
		Question: aggregates.QuestionActivation,
		Window:   aggregates.Window24h,
		Now:      now,
	})
	require.NoError(t, err)
	response, ok := result.(aggregates.ActivationResponse)
	require.True(t, ok)
	assert.Equal(t, int64(5), response.Total.Accounts)
	assert.Equal(t, int64(5), response.Total.Activated)
	require.Len(t, response.Days, 1)
	assert.Equal(t, "2026-11-28", response.Days[0].Day)
	assert.Equal(t, int64(5), response.Days[0].Accounts)
	assert.Equal(t, int64(5), response.Days[0].Activated)
}

func TestIntegration_HandlerResponses(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*testing.T, fixture)
		path  string
	}{
		{name: "Happy path: activation exposes aggregate labels only", setup: setupActivation, path: "/internal/analytics/activation"},
		{name: "Happy path: adoption exposes aggregate labels only", setup: setupAdoption, path: "/internal/analytics/adoption?window=28d"},
		{name: "Happy path: generation exposes aggregate labels only", setup: setupGeneration, path: "/internal/analytics/generation"},
		{name: "Happy path: quota exposes aggregate labels only", setup: setupQuota, path: "/internal/analytics/quota"},
		{name: "Happy path: retention exposes aggregate labels only", setup: setupRetention, path: "/internal/analytics/retention"},
		{name: "Happy path: campaign exposes aggregate labels only", setup: setupCampaign, path: "/internal/analytics/campaign?window=28d"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := dbtest.Database(t)
			f := fixture{db: db, ctx: context.Background(), now: fixedTestNow}
			test.setup(t, f)
			handler := aggregates.NewHandler(aggregates.NewMongoStore(db), aggregates.Options{
				Token: "test-token",
				Now:   func() time.Time { return fixedTestNow },
			})
			request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, test.path, nil)
			request.Header.Set(aggregates.TokenHeader, "test-token")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			assertNoSensitiveJSON(t, recorder.Body.Bytes())
		})
	}
}

func TestIntegration_HandlerCacheAndAuth(t *testing.T) {
	t.Run("Happy path: the cache hides a write for 60 seconds and the token gates the endpoint", func(t *testing.T) {
		db := dbtest.Database(t)
		f := fixture{db: db, ctx: context.Background(), now: fixedTestNow}
		setupAdoption(t, f)
		current := fixedTestNow
		handler := aggregates.NewHandler(aggregates.NewMongoStore(db), aggregates.Options{
			Token: "test-token",
			Now:   func() time.Time { return current },
		})

		unauthorized := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/internal/analytics/adoption", nil)
		unauthorizedRecorder := httptest.NewRecorder()
		handler.ServeHTTP(unauthorizedRecorder, unauthorized)
		assert.Equal(t, http.StatusNotFound, unauthorizedRecorder.Code)

		first := handlerRequest(t, handler, "/internal/analytics/adoption")
		require.Equal(t, http.StatusOK, first.Code, first.Body.String())

		actor := insertUser(t, f, 500, "paid", f.now.Add(-time.Hour), "")
		insertEvent(t, f, 500, "generation.accepted", actor, f.now.Add(-time.Hour), bson.D{})

		second := handlerRequest(t, handler, "/internal/analytics/adoption")
		assert.Equal(t, first.Body.String(), second.Body.String())

		current = current.Add(61 * time.Second)
		third := handlerRequest(t, handler, "/internal/analytics/adoption")
		assert.NotEqual(t, first.Body.String(), third.Body.String())
	})
}

func handlerRequest(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
	request.Header.Set(aggregates.TokenHeader, "test-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

var allowedKeys = map[string]bool{
	"question": true, "window": true, "plan": true, "template_id": true, "error_code": true,
	"week": true, "day": true, "total": true, "plans": true, "templates": true, "errors": true,
	"days": true, "cohorts": true, "weeks": true, "accounts": true, "activated": true,
	"succeeded": true, "failed": true, "rate": true, "d1": true, "d7": true, "d28": true,
	"campaign_accounts": true, "chat_accounts": true, "generation_accounts": true, "error": true,
}

func assertNoSensitiveJSON(t *testing.T, raw []byte) {
	t.Helper()
	require.NotContains(t, string(raw), "@")
	var value any
	require.NoError(t, json.Unmarshal(raw, &value))
	assertNoSensitiveValue(t, value)
}

func assertNoSensitiveValue(t *testing.T, value any) {
	t.Helper()
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			assert.True(t, allowedKeys[key], "response key %q is not an aggregate label", key)
			assertNoSensitiveValue(t, child)
		}
	case []any:
		for _, child := range typed {
			assertNoSensitiveValue(t, child)
		}
	case string:
		assert.NotRegexp(t, uuidPattern, typed, "response value looks like an identifier")
		assert.NotContains(t, strings.ToLower(typed), "secret")
		valid := datePattern.MatchString(typed) || labelPattern.MatchString(typed) ||
			typed == "24h" || typed == "7d" || typed == "28d" || typed == "12mo"
		assert.True(t, valid, "response value %q is not an aggregate label", typed)
	}
}
