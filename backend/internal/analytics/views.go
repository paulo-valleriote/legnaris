package analytics

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	viewMatch       = "$match"
	viewProject     = "$project"
	viewArrayElemAt = "$arrayElemAt"
	viewAccountID   = "$_id"
	viewCreatedAt   = "created_at"
)

const (
	ViewGenerationEvents = "analytics_generation_events"
	ViewActivation       = "analytics_activation"
	ViewCampaignMembers  = "analytics_campaign_members"
	ViewChatMessages     = "analytics_chat_messages"
)

type ViewSpec struct {
	Name     string
	Source   string
	Pipeline mongo.Pipeline
}

func Views() []ViewSpec {
	return []ViewSpec{
		{Name: ViewGenerationEvents, Source: EventsCollection, Pipeline: generationEventsPipeline()},
		{Name: ViewActivation, Source: "users", Pipeline: activationPipeline()},
		{Name: ViewCampaignMembers, Source: "campaigns", Pipeline: campaignMembersPipeline()},
		{Name: ViewChatMessages, Source: "campaign_chat_messages", Pipeline: chatMessagesPipeline()},
	}
}

func EnsureViews(ctx context.Context, database *mongo.Database) error {
	for _, view := range Views() {
		if err := ensureView(ctx, database, view); err != nil {
			return err
		}
	}
	return nil
}

func ensureView(ctx context.Context, database *mongo.Database, view ViewSpec) error {
	names, err := database.ListCollectionNames(ctx, bson.D{{Key: "name", Value: view.Name}})
	if err != nil {
		return fmt.Errorf("list analytics view %s: %w", view.Name, err)
	}
	if len(names) > 0 {
		return nil
	}
	if err := database.CreateView(ctx, view.Name, view.Source, view.Pipeline); err != nil {
		if isNamespaceExists(err) {
			return nil
		}
		return fmt.Errorf("create analytics view %s: %w", view.Name, err)
	}
	return nil
}

func isNamespaceExists(err error) bool {
	var commandErr mongo.CommandError
	return errors.As(err, &commandErr) && commandErr.Code == 48
}

func generationEventsPipeline() mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: viewMatch, Value: bson.D{{Key: "type", Value: bson.D{{Key: "$in", Value: bson.A{
			TypeGenerationAccepted, TypeGenerationSucceeded, TypeGenerationFailed, TypeQuotaExhausted,
		}}}}}}},
		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "users"},
			{Key: "localField", Value: "actor_id"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "account"},
		}}},
		{{Key: viewProject, Value: bson.D{
			{Key: fieldID, Value: 0},
			{Key: "type", Value: 1},
			{Key: "occurred_at", Value: 1},
			{Key: "actor_id", Value: 1},
			{Key: "plan", Value: bson.D{{Key: "$ifNull", Value: bson.A{
				bson.D{{Key: viewArrayElemAt, Value: bson.A{"$account.plan", 0}}},
				"free",
			}}}},
			{Key: "data", Value: 1},
		}}},
	}
}

func activationPipeline() mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "sheets"},
			{Key: "let", Value: bson.D{{Key: "account_id", Value: viewAccountID}}},
			{Key: "pipeline", Value: bson.A{
				bson.D{{Key: viewMatch, Value: bson.D{{Key: "$expr", Value: bson.D{{Key: "$eq", Value: bson.A{"$owner_id", "$$account_id"}}}}}}},
				bson.D{{Key: "$sort", Value: bson.D{{Key: viewCreatedAt, Value: 1}}}},
				bson.D{{Key: "$limit", Value: 1}},
			}},
			{Key: "as", Value: "first_sheet"},
		}}},
		{{Key: viewProject, Value: bson.D{
			{Key: fieldID, Value: 0},
			{Key: "user_id", Value: viewAccountID},
			{Key: viewCreatedAt, Value: 1},
			{Key: "plan", Value: bson.D{{Key: "$ifNull", Value: bson.A{"$plan", "free"}}}},
			{Key: "first_sheet_at", Value: bson.D{{Key: viewArrayElemAt, Value: bson.A{"$first_sheet.created_at", 0}}}},
			{Key: "template_id", Value: bson.D{{Key: viewArrayElemAt, Value: bson.A{"$first_sheet.template_id", 0}}}},
		}}},
	}
}

func campaignMembersPipeline() mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: viewMatch, Value: bson.D{{Key: "status", Value: "active"}}}},
		{{Key: "$unwind", Value: "$members"}},
		{{Key: viewProject, Value: bson.D{
			{Key: fieldID, Value: 0},
			{Key: "campaign_id", Value: viewAccountID},
			{Key: "user_id", Value: "$members.user_id"},
			{Key: "joined_at", Value: "$members.joined_at"},
		}}},
	}
}

func chatMessagesPipeline() mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: viewMatch, Value: bson.D{{Key: "deleted", Value: bson.D{{Key: "$ne", Value: true}}}}}},
		{{Key: viewProject, Value: bson.D{
			{Key: fieldID, Value: 0},
			{Key: "campaign_id", Value: 1},
			{Key: "author_id", Value: 1},
			{Key: viewCreatedAt, Value: 1},
		}}},
	}
}
