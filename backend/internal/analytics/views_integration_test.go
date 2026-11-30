package analytics_test

import (
	"context"
	"net/url"
	"os"
	"testing"
	"time"

	"legnaris/backend/internal/analytics"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	viewUserID   = "0190a1b2-0000-7000-8000-000000000001"
	viewSheetID  = "0190a1b2-0000-7000-8000-000000000002"
	viewSheet2ID = "0190a1b2-0000-7000-8000-000000000003"
	viewEventID  = "0190a1b2-0000-7000-8000-000000000004"
	viewCampaign = "0190a1b2-0000-7000-8000-000000000005"
	viewMessage  = "0190a1b2-0000-7000-8000-000000000006"
)

func TestIntegration_AnalyticsViews(t *testing.T) {
	database := dbtest.Database(t)
	ctx := context.Background()
	require.NoError(t, analytics.EnsureViews(ctx, database))
	require.NoError(t, analytics.EnsureViews(ctx, database))

	created := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	require.NoError(t, insertViewFixtures(ctx, database, created))

	t.Run("Happy path: generation events join the account plan and hide account PII", func(t *testing.T) {
		var row bson.M
		require.NoError(t, database.Collection(analytics.ViewGenerationEvents).
			FindOne(ctx, bson.D{{Key: "actor_id", Value: viewUserID}}).Decode(&row))
		assert.Equal(t, "generation.accepted", row["type"])
		assert.Equal(t, "paid", row["plan"])
		assert.NotContains(t, row, "email")
		assert.NotContains(t, row, "username")
	})

	t.Run("Happy path: activation uses the first Sheet and hides identity fields", func(t *testing.T) {
		var row bson.M
		require.NoError(t, database.Collection(analytics.ViewActivation).
			FindOne(ctx, bson.D{{Key: "user_id", Value: viewUserID}}).Decode(&row))
		assert.Equal(t, "fifth_character_v1", row["template_id"])
		assert.NotContains(t, row, "email")
		assert.NotContains(t, row, "username")
	})

	t.Run("Happy path: campaign and chat views expose ids and timestamps only", func(t *testing.T) {
		var campaign bson.M
		require.NoError(t, database.Collection(analytics.ViewCampaignMembers).
			FindOne(ctx, bson.D{{Key: "user_id", Value: viewUserID}}).Decode(&campaign))
		assert.Equal(t, viewCampaign, campaign["campaign_id"])
		assert.NotContains(t, campaign, "name")

		var message bson.M
		require.NoError(t, database.Collection(analytics.ViewChatMessages).
			FindOne(ctx, bson.D{{Key: "author_id", Value: viewUserID}}).Decode(&message))
		assert.Equal(t, viewCampaign, message["campaign_id"])
		assert.NotContains(t, message, "text")
	})

	t.Run("Happy path: the restricted reader can read the views and is refused the raw collections", func(t *testing.T) {
		reader := createRestrictedReader(t, database)
		readerDB := reader.Database(database.Name())

		_, err := readerDB.Collection(analytics.ViewGenerationEvents).Find(ctx, bson.D{})
		require.NoError(t, err)

		for _, collection := range []string{"users", "sheets", "campaigns", "campaign_chat_messages"} {
			var doc bson.M
			err := readerDB.Collection(collection).FindOne(ctx, bson.D{}).Decode(&doc)
			require.Error(t, err, "the analytics reader must not read %s", collection)
		}
	})
}

func insertViewFixtures(ctx context.Context, database *mongo.Database, created time.Time) error {
	if _, err := database.Collection("users").InsertOne(ctx, bson.D{
		{Key: "_id", Value: viewUserID},
		{Key: "email", Value: "secret@example.com"},
		{Key: "username", Value: "secret-user"},
		{Key: "plan", Value: "paid"},
		{Key: "created_at", Value: created},
	}); err != nil {
		return err
	}
	if _, err := database.Collection("sheets").InsertMany(ctx, []any{
		bson.D{{Key: "_id", Value: viewSheetID}, {Key: "owner_id", Value: viewUserID}, {Key: "template_id", Value: "fifth_character_v1"}, {Key: "created_at", Value: created.Add(2 * time.Hour)}},
		bson.D{{Key: "_id", Value: viewSheet2ID}, {Key: "owner_id", Value: viewUserID}, {Key: "template_id", Value: "other_v1"}, {Key: "created_at", Value: created.Add(48 * time.Hour)}},
	}); err != nil {
		return err
	}
	if _, err := database.Collection(analytics.EventsCollection).InsertOne(ctx, bson.D{
		{Key: "_id", Value: viewEventID},
		{Key: "type", Value: analytics.TypeGenerationAccepted},
		{Key: "occurred_at", Value: created.Add(3 * time.Hour)},
		{Key: "actor_id", Value: viewUserID},
		{Key: "data", Value: bson.D{{Key: "kind", Value: "character"}}},
	}); err != nil {
		return err
	}
	if _, err := database.Collection("campaigns").InsertOne(ctx, bson.D{
		{Key: "_id", Value: viewCampaign},
		{Key: "name", Value: "Secret Campaign"},
		{Key: "status", Value: "active"},
		{Key: "members", Value: bson.A{bson.D{{Key: "user_id", Value: viewUserID}, {Key: "joined_at", Value: created.Add(4 * time.Hour)}}}},
	}); err != nil {
		return err
	}
	if _, err := database.Collection("campaign_chat_messages").InsertOne(ctx, bson.D{
		{Key: "_id", Value: viewMessage},
		{Key: "campaign_id", Value: viewCampaign},
		{Key: "author_id", Value: viewUserID},
		{Key: "text", Value: "secret message"},
		{Key: "deleted", Value: false},
		{Key: "created_at", Value: created.Add(5 * time.Hour)},
	}); err != nil {
		return err
	}
	return nil
}

func createRestrictedReader(t *testing.T, database *mongo.Database) *mongo.Client {
	t.Helper()
	ctx := context.Background()
	const (
		user = "analytics_view_reader_test"
		role = "analyticsViewReaderTest"
		pass = "view-test-password"
	)
	privileges := bson.A{
		bson.D{{Key: "resource", Value: bson.D{{Key: "db", Value: database.Name()}, {Key: "collection", Value: analytics.EventsCollection}}}, {Key: "actions", Value: bson.A{"find"}}},
		bson.D{{Key: "resource", Value: bson.D{{Key: "db", Value: database.Name()}, {Key: "collection", Value: analytics.ViewGenerationEvents}}}, {Key: "actions", Value: bson.A{"find"}}},
		bson.D{{Key: "resource", Value: bson.D{{Key: "db", Value: database.Name()}, {Key: "collection", Value: analytics.ViewActivation}}}, {Key: "actions", Value: bson.A{"find"}}},
		bson.D{{Key: "resource", Value: bson.D{{Key: "db", Value: database.Name()}, {Key: "collection", Value: analytics.ViewCampaignMembers}}}, {Key: "actions", Value: bson.A{"find"}}},
		bson.D{{Key: "resource", Value: bson.D{{Key: "db", Value: database.Name()}, {Key: "collection", Value: analytics.ViewChatMessages}}}, {Key: "actions", Value: bson.A{"find"}}},
	}
	require.NoError(t, database.RunCommand(ctx, bson.D{
		{Key: "createRole", Value: role},
		{Key: "privileges", Value: privileges},
		{Key: "roles", Value: bson.A{}},
	}).Err())
	require.NoError(t, database.RunCommand(ctx, bson.D{
		{Key: "createUser", Value: user},
		{Key: "pwd", Value: pass},
		{Key: "roles", Value: bson.A{bson.D{{Key: "role", Value: role}, {Key: "db", Value: database.Name()}}}},
	}).Err())

	raw := os.Getenv("DATABASE_URI")
	parsed, err := url.Parse(raw)
	require.NoError(t, err)
	parsed.User = url.UserPassword(user, pass)
	parsed.Path = "/" + database.Name()
	query := parsed.Query()
	query.Set("authSource", database.Name())
	parsed.RawQuery = query.Encode()
	client, err := mongo.Connect(options.Client().ApplyURI(parsed.String()))
	require.NoError(t, err)
	t.Cleanup(func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(closeCtx)
	})
	require.NoError(t, client.Ping(ctx, nil))
	return client
}
