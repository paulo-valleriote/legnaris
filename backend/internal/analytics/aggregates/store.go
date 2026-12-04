package aggregates

import (
	"context"
	"fmt"
	"sort"
	"time"

	"legnaris/backend/internal/analytics"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	collectionEvents    = analytics.EventsCollection
	collectionUsers     = "users"
	collectionSheets    = "sheets"
	collectionCampaigns = "campaigns"
	collectionChat      = "campaign_chat_messages"

	fieldID         = "_id"
	fieldType       = "type"
	fieldOccurredAt = "occurred_at"
	fieldActorID    = "actor_id"
	fieldCreatedAt  = "created_at"
	fieldTemplateID = "template_id"
	fieldStatus     = "status"
	fieldPlan       = "plan"
	fieldDay        = "day"
	fieldWeeks      = "weeks"
	fieldActor      = "actor"
	fieldAccounts   = "accounts"
	fieldCampaign   = "campaign"
	fieldCampaignID = "campaign_id"
	fieldAuthorID   = "author_id"
	fieldDeleted    = "deleted"
	fieldActivated  = "activated"

	stageMatch        = "$match"
	stageGroup        = "$group"
	stageGte          = "$gte"
	stageLte          = "$lte"
	stageLt           = "$lt"
	stageNin          = "$nin"
	stageAddFields    = "$addFields"
	stageIfNull       = "$ifNull"
	stageSort         = "$sort"
	stageProject      = "$project"
	stageCond         = "$cond"
	stageAnd          = "$and"
	stageAdd          = "$add"
	stageFacet        = "$facet"
	stageSum          = "$sum"
	stageIn           = "$in"
	stageCount        = "$count"
	stageUnwind       = "$unwind"
	stageLookup       = "$lookup"
	stageDateToString = "$dateToString"

	keyTotal    = "total"
	keyDays     = "days"
	keyDate     = "date"
	keyUnit     = "unit"
	keyWeek     = "week"
	keyFrom     = "from"
	keyTimezone = "timezone"
	keyWeekVar  = "$$week"
	keyCode     = "code"
	keyFormat   = "format"
	keyFailed   = "failed"

	expressionActivated = "$activated"

	mongoDayFormat = "%Y-%m-%d"

	timezoneUTC = "UTC"
	unitDay     = "day"
	unitWeek    = "week"

	statusDeleting     = "deleting"
	statusDeletionDead = "deletion_dead"
	statusActive       = "active"

	planFree = "free"
	planPaid = "paid"

	quotaKindGenerationDaily = "generation_daily"

	dayFormat = "2006-01-02"

	minimumCell = 5

	millisPerDay  = int64(24 * time.Hour / time.Millisecond)
	millisPerWeek = 7 * millisPerDay

	retentionPeriod = 365 * 24 * time.Hour
)

type MongoStore struct {
	events    *mongo.Collection
	users     *mongo.Collection
	campaigns *mongo.Collection
	chat      *mongo.Collection
}

func NewMongoStore(database *mongo.Database) *MongoStore {
	return &MongoStore{
		events:    database.Collection(collectionEvents),
		users:     database.Collection(collectionUsers),
		campaigns: database.Collection(collectionCampaigns),
		chat:      database.Collection(collectionChat),
	}
}

func (s *MongoStore) Query(ctx context.Context, request Request) (any, error) {
	switch request.Question {
	case QuestionActivation:
		return s.activation(ctx, request)
	case QuestionAdoption:
		return s.adoption(ctx, request)
	case QuestionGeneration:
		return s.generation(ctx, request)
	case QuestionQuota:
		return s.quota(ctx, request)
	case QuestionRetention:
		return s.retention(ctx, request)
	case QuestionCampaign:
		return s.campaign(ctx, request)
	default:
		return nil, fmt.Errorf("unknown analytics question %q", request.Question)
	}
}

type activationFacet struct {
	Total []struct {
		Accounts  int64 `bson:"accounts"`
		Activated int64 `bson:"activated"`
	} `bson:"total"`
	Plans []struct {
		Plan      string `bson:"_id"`
		Accounts  int64  `bson:"accounts"`
		Activated int64  `bson:"activated"`
	} `bson:"plans"`
	Templates []struct {
		TemplateID string `bson:"_id"`
		Activated  int64  `bson:"activated"`
	} `bson:"templates"`
	Days []struct {
		ID struct {
			Day  string `bson:"day"`
			Plan string `bson:"plan"`
		} `bson:"_id"`
		Accounts  int64 `bson:"accounts"`
		Activated int64 `bson:"activated"`
	} `bson:"days"`
	DayTemplates []struct {
		ID struct {
			Day        string `bson:"day"`
			TemplateID string `bson:"template_id"`
		} `bson:"_id"`
		Activated int64 `bson:"activated"`
	} `bson:"day_templates"`
}

func (s *MongoStore) activation(ctx context.Context, request Request) (ActivationResponse, error) {
	cursor, err := s.users.Aggregate(ctx, activationPipeline(request))
	if err != nil {
		return ActivationResponse{}, fmt.Errorf("aggregate activation: %w", err)
	}
	var facets []activationFacet
	if err := cursor.All(ctx, &facets); err != nil {
		return ActivationResponse{}, fmt.Errorf("decode activation: %w", err)
	}

	response := ActivationResponse{
		Question:  string(QuestionActivation),
		Window:    string(request.Window),
		Plan:      request.Plan,
		Plans:     make([]ActivationRow, 0),
		Templates: make([]TemplateRow, 0),
		Days:      make([]ActivationDayRow, 0),
	}
	if len(facets) == 0 {
		return response, nil
	}
	facet := facets[0]
	if len(facet.Total) > 0 {
		response.Total.Accounts = facet.Total[0].Accounts
		response.Total.Activated = facet.Total[0].Activated
		response.Total.Rate = ratio(response.Total.Activated, response.Total.Accounts)
	}
	for _, row := range facet.Plans {
		if row.Accounts < minimumCell || row.Activated < minimumCell {
			continue
		}
		response.Plans = append(response.Plans, ActivationRow{
			Plan:      row.Plan,
			Accounts:  row.Accounts,
			Activated: row.Activated,
			Rate:      ratio(row.Activated, row.Accounts),
		})
	}
	sort.Slice(response.Plans, func(i, j int) bool {
		return response.Plans[i].Plan < response.Plans[j].Plan
	})
	for _, row := range facet.Templates {
		if response.Total.Accounts < minimumCell || row.Activated < minimumCell {
			continue
		}
		response.Templates = append(response.Templates, TemplateRow{
			TemplateID: row.TemplateID,
			Accounts:   response.Total.Accounts,
			Activated:  row.Activated,
			Rate:       ratio(row.Activated, response.Total.Accounts),
		})
	}
	sort.Slice(response.Templates, func(i, j int) bool {
		return response.Templates[i].TemplateID < response.Templates[j].TemplateID
	})

	response.Days = activationDays(facet)
	return response, nil
}

func activationDays(facet activationFacet) []ActivationDayRow {
	days := make(map[string]*ActivationDayRow, len(facet.Days))
	order := make([]string, 0, len(facet.Days))
	for _, row := range facet.Days {
		day, found := days[row.ID.Day]
		if !found {
			day = &ActivationDayRow{
				Day:       row.ID.Day,
				Plans:     make([]ActivationRow, 0),
				Templates: make([]TemplateRow, 0),
			}
			days[row.ID.Day] = day
			order = append(order, row.ID.Day)
		}
		day.Accounts += row.Accounts
		day.Activated += row.Activated
		if row.Accounts < minimumCell || row.Activated < minimumCell {
			continue
		}
		day.Plans = append(day.Plans, ActivationRow{
			Plan:      row.ID.Plan,
			Accounts:  row.Accounts,
			Activated: row.Activated,
			Rate:      ratio(row.Activated, row.Accounts),
		})
	}
	for _, row := range facet.DayTemplates {
		day, found := days[row.ID.Day]
		if !found || day.Accounts < minimumCell || row.Activated < minimumCell {
			continue
		}
		day.Templates = append(day.Templates, TemplateRow{
			TemplateID: row.ID.TemplateID,
			Accounts:   day.Accounts,
			Activated:  row.Activated,
			Rate:       ratio(row.Activated, day.Accounts),
		})
	}
	sort.Strings(order)
	rows := make([]ActivationDayRow, 0, len(order))
	for _, key := range order {
		day := days[key]
		if day.Accounts < minimumCell || day.Activated < minimumCell {
			continue
		}
		day.Rate = ratio(day.Activated, day.Accounts)
		sort.Slice(day.Plans, func(i, j int) bool {
			return day.Plans[i].Plan < day.Plans[j].Plan
		})
		sort.Slice(day.Templates, func(i, j int) bool {
			return day.Templates[i].TemplateID < day.Templates[j].TemplateID
		})
		rows = append(rows, *day)
	}
	return rows
}

func activationRange(request Request) (time.Time, time.Time) {
	now := request.Now.UTC()
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	days := 1
	if request.Window == Window7d {
		days = 7
	}
	if request.Window == Window28d {
		days = 28
	}
	return end.AddDate(0, 0, -days), end
}

func activationPipeline(request Request) mongo.Pipeline {
	start, end := activationRange(request)
	pipeline := mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldCreatedAt, Value: bson.D{{Key: stageGte, Value: start}, {Key: stageLt, Value: end}}},
			{Key: fieldStatus, Value: bson.D{{Key: stageNin, Value: bson.A{statusDeleting, statusDeletionDead}}}},
		}}},
		{{Key: stageAddFields, Value: bson.D{
			{Key: fieldPlan, Value: bson.D{{Key: stageIfNull, Value: bson.A{"$" + fieldPlan, planFree}}}},
			{Key: fieldDay, Value: bson.D{{Key: stageDateToString, Value: bson.D{
				{Key: keyFormat, Value: mongoDayFormat},
				{Key: keyDate, Value: "$" + fieldCreatedAt},
				{Key: keyTimezone, Value: timezoneUTC},
			}}}},
		}}},
	}
	if request.Plan != "" {
		pipeline = append(pipeline, bson.D{{Key: stageMatch, Value: bson.D{{Key: fieldPlan, Value: request.Plan}}}})
	}
	return append(pipeline, activationLookupStage(request.Now), activationProjectStage(), activationFacetStage())
}

func activationLookupStage(now time.Time) bson.D {
	return bson.D{{Key: "$lookup", Value: bson.D{
		{Key: keyFrom, Value: collectionSheets},
		{Key: "let", Value: bson.D{{Key: "account_id", Value: "$" + fieldID}}},
		{Key: "pipeline", Value: mongo.Pipeline{
			{{Key: stageMatch, Value: bson.D{
				{Key: fieldCreatedAt, Value: bson.D{{Key: stageLte, Value: now}}},
				{Key: "$expr", Value: bson.D{{Key: "$eq", Value: bson.A{"$owner_id", "$$account_id"}}}},
			}}},
			{{Key: stageSort, Value: bson.D{{Key: fieldCreatedAt, Value: 1}}}},
			{{Key: "$limit", Value: 1}},
			{{Key: stageProject, Value: bson.D{
				{Key: fieldCreatedAt, Value: 1},
				{Key: fieldTemplateID, Value: 1},
				{Key: fieldID, Value: 0},
			}}},
		}},
		{Key: "as", Value: "first_sheet"},
	}}}
}

func activationProjectStage() bson.D {
	firstSheet := func(field string) bson.D {
		return bson.D{{Key: stageIfNull, Value: bson.A{
			bson.D{{Key: "$arrayElemAt", Value: bson.A{"$first_sheet." + field, 0}}},
			nil,
		}}}
	}
	return bson.D{{Key: stageProject, Value: bson.D{
		{Key: fieldPlan, Value: 1},
		{Key: fieldDay, Value: 1},
		{Key: fieldTemplateID, Value: firstSheet(fieldTemplateID)},
		{Key: fieldActivated, Value: bson.D{{Key: stageCond, Value: bson.A{
			bson.D{{Key: stageAnd, Value: bson.A{
				bson.D{{Key: stageGte, Value: bson.A{firstSheet(fieldCreatedAt), "$" + fieldCreatedAt}}},
				bson.D{{Key: stageLte, Value: bson.A{firstSheet(fieldCreatedAt), bson.D{{Key: stageAdd, Value: bson.A{"$" + fieldCreatedAt, millisPerDay}}}}}},
			}}},
			1,
			0,
		}}}},
	}}}
}

func activationFacetStage() bson.D {
	return bson.D{{Key: stageFacet, Value: bson.D{
		{Key: keyTotal, Value: mongo.Pipeline{
			{{Key: stageGroup, Value: bson.D{
				{Key: fieldID, Value: nil},
				{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				{Key: fieldActivated, Value: bson.D{{Key: stageSum, Value: expressionActivated}}},
			}}},
		}},
		{Key: "plans", Value: mongo.Pipeline{
			{{Key: stageGroup, Value: bson.D{
				{Key: fieldID, Value: "$" + fieldPlan},
				{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				{Key: fieldActivated, Value: bson.D{{Key: stageSum, Value: expressionActivated}}},
			}}},
		}},
		{Key: "templates", Value: mongo.Pipeline{
			{{Key: stageMatch, Value: bson.D{
				{Key: fieldActivated, Value: 1},
				{Key: fieldTemplateID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
			}}},
			{{Key: stageGroup, Value: bson.D{
				{Key: fieldID, Value: "$" + fieldTemplateID},
				{Key: fieldActivated, Value: bson.D{{Key: stageSum, Value: 1}}},
			}}},
		}},
		{Key: keyDays, Value: mongo.Pipeline{
			{{Key: stageGroup, Value: bson.D{
				{Key: fieldID, Value: bson.D{
					{Key: fieldDay, Value: "$" + fieldDay},
					{Key: fieldPlan, Value: "$" + fieldPlan},
				}},
				{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				{Key: fieldActivated, Value: bson.D{{Key: stageSum, Value: expressionActivated}}},
			}}},
		}},
		{Key: "day_templates", Value: mongo.Pipeline{
			{{Key: stageMatch, Value: bson.D{
				{Key: fieldActivated, Value: 1},
				{Key: fieldTemplateID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
			}}},
			{{Key: stageGroup, Value: bson.D{
				{Key: fieldID, Value: bson.D{
					{Key: fieldDay, Value: "$" + fieldDay},
					{Key: fieldTemplateID, Value: "$" + fieldTemplateID},
				}},
				{Key: fieldActivated, Value: bson.D{{Key: stageSum, Value: 1}}},
			}}},
		}},
	}}}
}

type adoptionFacet struct {
	Total []struct {
		Accounts int64 `bson:"accounts"`
	} `bson:"total"`
	Plans []struct {
		Plan     string `bson:"_id"`
		Accounts int64  `bson:"accounts"`
	} `bson:"plans"`
}

func (s *MongoStore) adoption(ctx context.Context, request Request) (AdoptionResponse, error) {
	cursor, err := s.events.Aggregate(ctx, adoptionPipeline(request))
	if err != nil {
		return AdoptionResponse{}, fmt.Errorf("aggregate adoption: %w", err)
	}
	var facets []adoptionFacet
	if err := cursor.All(ctx, &facets); err != nil {
		return AdoptionResponse{}, fmt.Errorf("decode adoption: %w", err)
	}

	response := AdoptionResponse{
		Question: string(QuestionAdoption),
		Window:   string(request.Window),
		Plan:     request.Plan,
		Plans:    make([]AdoptionRow, 0),
	}
	if len(facets) == 0 {
		return response, nil
	}
	if len(facets[0].Total) > 0 {
		response.Total.Accounts = facets[0].Total[0].Accounts
	}
	for _, row := range facets[0].Plans {
		if row.Accounts < minimumCell {
			continue
		}
		response.Plans = append(response.Plans, AdoptionRow{Plan: row.Plan, Accounts: row.Accounts})
	}
	sort.Slice(response.Plans, func(i, j int) bool {
		return response.Plans[i].Plan < response.Plans[j].Plan
	})
	return response, nil
}

func adoptionPipeline(request Request) mongo.Pipeline {
	pipeline := mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldType, Value: analytics.TypeGenerationAccepted},
			{Key: fieldOccurredAt, Value: bson.D{{Key: stageGte, Value: request.Window.start(request.Now)}, {Key: stageLte, Value: request.Now}}},
			{Key: fieldActorID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
		}}},
	}
	pipeline = append(pipeline, planLookupStages(request.Plan)...)
	pipeline = append(pipeline,
		bson.D{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: bson.D{{Key: fieldActor, Value: "$" + fieldActorID}, {Key: fieldPlan, Value: "$" + fieldPlan}}},
		}}},
		bson.D{{Key: stageFacet, Value: bson.D{
			{Key: keyTotal, Value: mongo.Pipeline{
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: nil},
					{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
			}},
			{Key: "plans", Value: mongo.Pipeline{
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: "$" + fieldID + ".plan"},
					{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
			}},
		}}},
	)
	return pipeline
}

func planLookupStages(plan string) mongo.Pipeline {
	pipeline := mongo.Pipeline{
		{{Key: "$lookup", Value: bson.D{
			{Key: keyFrom, Value: collectionUsers},
			{Key: "localField", Value: fieldActorID},
			{Key: "foreignField", Value: fieldID},
			{Key: "as", Value: "account"},
		}}},
		{{Key: stageAddFields, Value: bson.D{
			{Key: fieldPlan, Value: bson.D{{Key: stageIfNull, Value: bson.A{
				bson.D{{Key: "$arrayElemAt", Value: bson.A{"$account." + fieldPlan, 0}}},
				planFree,
			}}}},
		}}},
	}
	if plan != "" {
		pipeline = append(pipeline, bson.D{{Key: stageMatch, Value: bson.D{{Key: fieldPlan, Value: plan}}}})
	}
	return pipeline
}

type generationFacet struct {
	Total []struct {
		Type  string `bson:"_id"`
		Count int64  `bson:"n"`
	} `bson:"total"`
	Errors []struct {
		ErrorCode string `bson:"_id"`
		Failed    int64  `bson:"failed"`
		Accounts  int64  `bson:"accounts"`
	} `bson:"errors"`
	Days []struct {
		ID struct {
			Day  string `bson:"day"`
			Type string `bson:"type"`
		} `bson:"_id"`
		Count int64 `bson:"n"`
	} `bson:"days"`
	DayErrors []struct {
		ID struct {
			Day  string `bson:"day"`
			Code string `bson:"code"`
		} `bson:"_id"`
		Failed   int64 `bson:"failed"`
		Accounts int64 `bson:"accounts"`
	} `bson:"day_errors"`
}

func (s *MongoStore) generation(ctx context.Context, request Request) (GenerationResponse, error) {
	cursor, err := s.events.Aggregate(ctx, generationPipeline(request))
	if err != nil {
		return GenerationResponse{}, fmt.Errorf("aggregate generation: %w", err)
	}
	var facets []generationFacet
	if err := cursor.All(ctx, &facets); err != nil {
		return GenerationResponse{}, fmt.Errorf("decode generation: %w", err)
	}

	response := GenerationResponse{
		Question: string(QuestionGeneration),
		Window:   string(request.Window),
		Errors:   make([]GenerationFailure, 0),
		Days:     make([]GenerationDayRow, 0),
	}
	if len(facets) == 0 {
		return response, nil
	}
	for _, row := range facets[0].Total {
		switch row.Type {
		case analytics.TypeGenerationSucceeded:
			response.Total.Succeeded = row.Count
		case analytics.TypeGenerationFailed:
			response.Total.Failed = row.Count
		}
	}
	terminal := response.Total.Succeeded + response.Total.Failed
	response.Total.Rate = ratio(response.Total.Succeeded, terminal)
	for _, row := range facets[0].Errors {
		if row.Accounts < minimumCell {
			continue
		}
		response.Errors = append(response.Errors, GenerationFailure{
			ErrorCode: row.ErrorCode,
			Failed:    row.Failed,
			Accounts:  row.Accounts,
			Rate:      ratio(row.Failed, terminal),
		})
	}
	sort.Slice(response.Errors, func(i, j int) bool {
		return response.Errors[i].ErrorCode < response.Errors[j].ErrorCode
	})

	response.Days = generationDays(facets[0])
	return response, nil
}

func generationDays(facet generationFacet) []GenerationDayRow {
	days := make(map[string]*GenerationDayRow, len(facet.Days))
	for _, row := range facet.Days {
		day, found := days[row.ID.Day]
		if !found {
			day = &GenerationDayRow{Day: row.ID.Day, Errors: make([]GenerationFailure, 0)}
			days[row.ID.Day] = day
		}
		switch row.ID.Type {
		case analytics.TypeGenerationSucceeded:
			day.Succeeded = row.Count
		case analytics.TypeGenerationFailed:
			day.Failed = row.Count
		}
	}
	for _, row := range facet.DayErrors {
		day, found := days[row.ID.Day]
		if !found || row.Accounts < minimumCell {
			continue
		}
		day.Errors = append(day.Errors, GenerationFailure{
			ErrorCode: row.ID.Code,
			Failed:    row.Failed,
			Accounts:  row.Accounts,
			Rate:      ratio(row.Failed, day.Succeeded+day.Failed),
		})
	}
	order := make([]string, 0, len(days))
	for key := range days {
		order = append(order, key)
	}
	sort.Strings(order)
	rows := make([]GenerationDayRow, 0, len(order))
	for _, key := range order {
		day := days[key]
		day.Rate = ratio(day.Succeeded, day.Succeeded+day.Failed)
		sort.Slice(day.Errors, func(i, j int) bool {
			return day.Errors[i].ErrorCode < day.Errors[j].ErrorCode
		})
		rows = append(rows, *day)
	}
	return rows
}

func generationPipeline(request Request) mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldType, Value: bson.D{{Key: stageIn, Value: bson.A{analytics.TypeGenerationSucceeded, analytics.TypeGenerationFailed}}}},
			{Key: fieldOccurredAt, Value: bson.D{{Key: stageGte, Value: request.Window.start(request.Now)}, {Key: stageLte, Value: request.Now}}},
		}}},
		{{Key: stageAddFields, Value: bson.D{
			{Key: fieldDay, Value: bson.D{{Key: stageDateToString, Value: bson.D{
				{Key: keyFormat, Value: mongoDayFormat},
				{Key: keyDate, Value: "$" + fieldOccurredAt},
				{Key: keyTimezone, Value: timezoneUTC},
			}}}},
		}}},
		{{Key: stageFacet, Value: bson.D{
			{Key: keyTotal, Value: mongo.Pipeline{
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: "$" + fieldType},
					{Key: "n", Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
			}},
			{Key: "errors", Value: mongo.Pipeline{
				{{Key: stageMatch, Value: bson.D{
					{Key: fieldType, Value: analytics.TypeGenerationFailed},
					{Key: fieldActorID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
					{Key: "data.error_code", Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
				}}},
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: bson.D{
						{Key: keyCode, Value: "$data.error_code"},
						{Key: fieldActor, Value: "$" + fieldActorID},
					}},
					{Key: keyFailed, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: "$" + fieldID + ".code"},
					{Key: keyFailed, Value: bson.D{{Key: stageSum, Value: "$failed"}}},
					{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
			}},
			{Key: keyDays, Value: mongo.Pipeline{
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: bson.D{
						{Key: fieldDay, Value: "$" + fieldDay},
						{Key: fieldType, Value: "$" + fieldType},
					}},
					{Key: "n", Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
			}},
			{Key: "day_errors", Value: mongo.Pipeline{
				{{Key: stageMatch, Value: bson.D{
					{Key: fieldType, Value: analytics.TypeGenerationFailed},
					{Key: fieldActorID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
					{Key: "data.error_code", Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
				}}},
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: bson.D{
						{Key: fieldDay, Value: "$" + fieldDay},
						{Key: keyCode, Value: "$data.error_code"},
						{Key: fieldActor, Value: "$" + fieldActorID},
					}},
					{Key: keyFailed, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
				{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: bson.D{
						{Key: fieldDay, Value: "$" + fieldID + "." + fieldDay},
						{Key: keyCode, Value: "$" + fieldID + ".code"},
					}},
					{Key: keyFailed, Value: bson.D{{Key: stageSum, Value: "$failed"}}},
					{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
			}},
		}}},
	}
}

type quotaFacet struct {
	Quota []struct {
		Count int64 `bson:"n"`
	} `bson:"quota"`
	Days []struct {
		ID struct {
			Day  string `bson:"day"`
			Plan string `bson:"plan"`
		} `bson:"_id"`
		Accounts int64 `bson:"accounts"`
	} `bson:"days"`
	Generation []struct {
		Count int64 `bson:"n"`
	} `bson:"generation"`
}

func (s *MongoStore) quota(ctx context.Context, request Request) (QuotaResponse, error) {
	cursor, err := s.events.Aggregate(ctx, quotaPipeline(request))
	if err != nil {
		return QuotaResponse{}, fmt.Errorf("aggregate quota: %w", err)
	}
	var facets []quotaFacet
	if err := cursor.All(ctx, &facets); err != nil {
		return QuotaResponse{}, fmt.Errorf("decode quota: %w", err)
	}

	response := QuotaResponse{
		Question: string(QuestionQuota),
		Window:   string(request.Window),
		Plan:     request.Plan,
		Days:     make([]QuotaDayRow, 0),
	}
	if len(facets) == 0 {
		return response, nil
	}
	if len(facets[0].Quota) > 0 {
		response.Total.Accounts = facets[0].Quota[0].Count
	}
	if len(facets[0].Generation) > 0 {
		response.Total.GenerationAccounts = facets[0].Generation[0].Count
	}
	response.Total.Rate = ratio(response.Total.Accounts, response.Total.GenerationAccounts)
	for _, row := range facets[0].Days {
		if row.Accounts < minimumCell {
			continue
		}
		response.Days = append(response.Days, QuotaDayRow{
			Day:      row.ID.Day,
			Plan:     row.ID.Plan,
			Accounts: row.Accounts,
			Rate:     ratio(row.Accounts, response.Total.GenerationAccounts),
		})
	}
	return response, nil
}

func quotaPipeline(request Request) mongo.Pipeline {
	pipeline := mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldType, Value: bson.D{{Key: stageIn, Value: bson.A{
				analytics.TypeQuotaExhausted, analytics.TypeGenerationAccepted, analytics.TypeGenerationSucceeded, analytics.TypeGenerationFailed,
			}}}},
			{Key: fieldOccurredAt, Value: bson.D{{Key: stageGte, Value: request.Window.start(request.Now)}, {Key: stageLte, Value: request.Now}}},
			{Key: fieldActorID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
		}}},
	}
	pipeline = append(pipeline, planLookupStages(request.Plan)...)
	pipeline = append(pipeline,
		bson.D{{Key: stageAddFields, Value: bson.D{
			{Key: fieldDay, Value: bson.D{{Key: stageDateToString, Value: bson.D{
				{Key: keyFormat, Value: mongoDayFormat},
				{Key: keyDate, Value: "$" + fieldOccurredAt},
				{Key: keyTimezone, Value: timezoneUTC},
			}}}},
		}}},
		bson.D{{Key: stageFacet, Value: bson.D{
			{Key: "quota", Value: quotaEventPipeline(
				bson.D{{Key: stageGroup, Value: bson.D{{Key: fieldID, Value: "$" + fieldActorID}}}},
				bson.D{{Key: stageCount, Value: "n"}},
			)},
			{Key: keyDays, Value: quotaEventPipeline(
				bson.D{{Key: stageGroup, Value: bson.D{{Key: fieldID, Value: bson.D{
					{Key: fieldDay, Value: "$" + fieldDay},
					{Key: fieldPlan, Value: "$" + fieldPlan},
					{Key: fieldActor, Value: "$" + fieldActorID},
				}}}}},
				bson.D{{Key: stageGroup, Value: bson.D{
					{Key: fieldID, Value: bson.D{{Key: fieldDay, Value: "$" + fieldID + "." + fieldDay}, {Key: fieldPlan, Value: "$" + fieldID + ".plan"}}},
					{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
				}}},
				bson.D{{Key: stageSort, Value: bson.D{{Key: fieldID + "." + fieldDay, Value: 1}, {Key: fieldID + ".plan", Value: 1}}}},
			)},
			{Key: "generation", Value: mongo.Pipeline{
				{{Key: stageMatch, Value: bson.D{{Key: fieldType, Value: bson.D{{Key: stageIn, Value: bson.A{
					analytics.TypeGenerationAccepted, analytics.TypeGenerationSucceeded, analytics.TypeGenerationFailed,
				}}}}}}},
				{{Key: stageGroup, Value: bson.D{{Key: fieldID, Value: "$" + fieldActorID}}}},
				{{Key: stageCount, Value: "n"}},
			}},
		}}},
	)
	return pipeline
}

func quotaEventPipeline(stages ...bson.D) mongo.Pipeline {
	pipeline := mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldType, Value: analytics.TypeQuotaExhausted},
			{Key: "data.quota_kind", Value: quotaKindGenerationDaily},
		}}},
	}
	return append(pipeline, stages...)
}

type retentionRow struct {
	Week     time.Time `bson:"_id"`
	Accounts int64     `bson:"accounts"`
	D1       int64     `bson:"d1"`
	D7       int64     `bson:"d7"`
	D28      int64     `bson:"d28"`
}

func (s *MongoStore) retention(ctx context.Context, request Request) (RetentionResponse, error) {
	cutoff := request.Now.Add(-retentionPeriod)
	cursor, err := s.events.Aggregate(ctx, retentionPipeline(cutoff, request.Now), options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return RetentionResponse{}, fmt.Errorf("aggregate retention: %w", err)
	}
	var rows []retentionRow
	if err := cursor.All(ctx, &rows); err != nil {
		return RetentionResponse{}, fmt.Errorf("decode retention: %w", err)
	}

	response := RetentionResponse{
		Question: string(QuestionRetention),
		Window:   string(WindowRetention),
		Cohorts:  make([]RetentionCohort, 0),
	}
	for _, row := range rows {
		cohort := row.Week.UTC()
		if cohort.Before(cutoff) || row.Accounts < minimumCell {
			continue
		}
		if cohort.AddDate(0, 0, 35).After(request.Now) {
			continue
		}
		response.Cohorts = append(response.Cohorts, RetentionCohort{
			Week:     cohort.Format(dayFormat),
			Accounts: row.Accounts,
			D1:       ratio(row.D1, row.Accounts),
			D7:       ratio(row.D7, row.Accounts),
			D28:      ratio(row.D28, row.Accounts),
		})
	}
	return response, nil
}

func retentionPipeline(cutoff, now time.Time) mongo.Pipeline {
	day := func(expression any) bson.D {
		return bson.D{{Key: "$dateTrunc", Value: bson.D{
			{Key: keyDate, Value: expression},
			{Key: keyUnit, Value: unitDay},
			{Key: keyTimezone, Value: timezoneUTC},
		}}}
	}
	retained := func(days int) bson.D {
		return bson.D{{Key: stageIn, Value: bson.A{
			bson.D{{Key: "$dateAdd", Value: bson.D{
				{Key: "startDate", Value: "$first_day"},
				{Key: keyUnit, Value: unitDay},
				{Key: "amount", Value: days},
			}}},
			"$days",
		}}}
	}
	return mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldOccurredAt, Value: bson.D{{Key: stageGte, Value: cutoff}, {Key: stageLte, Value: now}}},
			{Key: fieldActorID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
		}}},
		{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: "$" + fieldActorID},
			{Key: "first", Value: bson.D{{Key: "$min", Value: "$" + fieldOccurredAt}}},
			{Key: keyDays, Value: bson.D{{Key: "$addToSet", Value: day("$" + fieldOccurredAt)}}},
		}}},
		{{Key: stageProject, Value: bson.D{
			{Key: "first_day", Value: day("$first")},
			{Key: "cohort", Value: bson.D{{Key: "$dateTrunc", Value: bson.D{
				{Key: keyDate, Value: day("$first")},
				{Key: keyUnit, Value: unitWeek},
				{Key: "startOfWeek", Value: "monday"},
				{Key: keyTimezone, Value: timezoneUTC},
			}}}},
			{Key: keyDays, Value: 1},
		}}},
		{{Key: stageProject, Value: bson.D{
			{Key: "cohort", Value: 1},
			{Key: "d1", Value: retained(1)},
			{Key: "d7", Value: retained(7)},
			{Key: "d28", Value: retained(28)},
		}}},
		{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: "$cohort"},
			{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
			{Key: "d1", Value: bson.D{{Key: stageSum, Value: bson.D{{Key: stageCond, Value: bson.A{"$d1", 1, 0}}}}}},
			{Key: "d7", Value: bson.D{{Key: stageSum, Value: bson.D{{Key: stageCond, Value: bson.A{"$d7", 1, 0}}}}}},
			{Key: "d28", Value: bson.D{{Key: stageSum, Value: bson.D{{Key: stageCond, Value: bson.A{"$d28", 1, 0}}}}}},
		}}},
		{{Key: stageSort, Value: bson.D{{Key: fieldID, Value: 1}}}},
	}
}

func (s *MongoStore) campaign(ctx context.Context, request Request) (CampaignResponse, error) {
	buckets := campaignBuckets(request)
	campaignCounts, err := s.campaignWeekCounts(ctx, buckets, request.Now)
	if err != nil {
		return CampaignResponse{}, err
	}
	chatCounts, err := s.chatWeekCounts(ctx, buckets, request.Now)
	if err != nil {
		return CampaignResponse{}, err
	}
	totalCampaign, err := s.campaignTotal(ctx, request.Now)
	if err != nil {
		return CampaignResponse{}, err
	}
	totalChat, err := s.chatTotal(ctx, request.Window.start(request.Now), request.Now)
	if err != nil {
		return CampaignResponse{}, err
	}

	response := CampaignResponse{
		Question: string(QuestionCampaign),
		Window:   string(request.Window),
		Total: CampaignTotal{
			CampaignAccounts: totalCampaign,
			ChatAccounts:     totalChat,
			Rate:             ratePointer(totalChat, totalCampaign),
		},
		Weeks: make([]CampaignWeek, 0),
	}
	for _, bucket := range buckets {
		var campaignAccounts, chatAccounts *int64
		if value := campaignCounts[bucket]; value >= minimumCell {
			campaignAccounts = &value
		}
		if value := chatCounts[bucket]; value >= minimumCell {
			chatAccounts = &value
		}
		if campaignAccounts == nil && chatAccounts == nil {
			continue
		}
		row := CampaignWeek{Week: bucket.Format(dayFormat), CampaignAccounts: campaignAccounts, ChatAccounts: chatAccounts}
		if campaignAccounts != nil && chatAccounts != nil {
			row.Rate = ratePointer(*chatAccounts, *campaignAccounts)
		}
		response.Weeks = append(response.Weeks, row)
	}
	return response, nil
}

func campaignBuckets(request Request) []time.Time {
	now := request.Now.UTC().Truncate(time.Millisecond)
	count := 1
	if request.Window == Window28d {
		count = 4
	}
	buckets := make([]time.Time, 0, count)
	for index := count - 1; index >= 0; index-- {
		buckets = append(buckets, now.Add(-time.Duration(index+1)*7*24*time.Hour))
	}
	return buckets
}

func (s *MongoStore) campaignWeekCounts(ctx context.Context, buckets []time.Time, now time.Time) (map[time.Time]int64, error) {
	cursor, err := s.campaigns.Aggregate(ctx, campaignWeekPipeline(buckets, now))
	if err != nil {
		return nil, fmt.Errorf("aggregate campaign weeks: %w", err)
	}
	var rows []struct {
		Week     time.Time `bson:"_id"`
		Accounts int64     `bson:"accounts"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode campaign weeks: %w", err)
	}
	counts := make(map[time.Time]int64, len(rows))
	for _, row := range rows {
		counts[row.Week.UTC()] = row.Accounts
	}
	return counts, nil
}

func campaignWeekPipeline(buckets []time.Time, now time.Time) mongo.Pipeline {
	weekFilter := func(expression any) bson.D {
		return bson.D{{Key: "$filter", Value: bson.D{
			{Key: "input", Value: bson.D{{Key: "$literal", Value: buckets}}},
			{Key: "as", Value: keyWeek},
			{Key: "cond", Value: bson.D{{Key: stageAnd, Value: bson.A{
				bson.D{{Key: stageLt, Value: bson.A{expression, bson.D{{Key: stageAdd, Value: bson.A{keyWeekVar, millisPerWeek}}}}}},
				bson.D{{Key: stageLt, Value: bson.A{"$" + fieldCreatedAt, bson.D{{Key: stageAdd, Value: bson.A{keyWeekVar, millisPerWeek}}}}}},
			}}}},
		}}}
	}
	return mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldStatus, Value: statusActive},
			{Key: fieldCreatedAt, Value: bson.D{{Key: stageLte, Value: now}}},
		}}},
		{{Key: stageUnwind, Value: "$members"}},
		{{Key: stageMatch, Value: bson.D{
			{Key: "members.user_id", Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
			{Key: "members.joined_at", Value: bson.D{{Key: stageLte, Value: now}}},
		}}},
		{{Key: stageProject, Value: bson.D{
			{Key: "member", Value: "$members.user_id"},
			{Key: fieldWeeks, Value: weekFilter("$members.joined_at")},
		}}},
		{{Key: stageUnwind, Value: "$" + fieldWeeks}},
		{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: bson.D{{Key: keyWeek, Value: "$" + fieldWeeks}, {Key: "member", Value: "$member"}}},
		}}},
		{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: "$" + fieldID + ".week"},
			{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
		}}},
	}
}

func (s *MongoStore) campaignTotal(ctx context.Context, now time.Time) (int64, error) {
	cursor, err := s.campaigns.Aggregate(ctx, mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldStatus, Value: statusActive},
			{Key: fieldCreatedAt, Value: bson.D{{Key: stageLte, Value: now}}},
		}}},
		{{Key: stageUnwind, Value: "$members"}},
		{{Key: stageMatch, Value: bson.D{
			{Key: "members.user_id", Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
			{Key: "members.joined_at", Value: bson.D{{Key: stageLte, Value: now}}},
		}}},
		{{Key: stageGroup, Value: bson.D{{Key: fieldID, Value: "$members.user_id"}}}},
		{{Key: stageCount, Value: "n"}},
	})
	if err != nil {
		return 0, fmt.Errorf("aggregate campaign total: %w", err)
	}
	return firstCount(ctx, cursor)
}

func (s *MongoStore) chatWeekCounts(ctx context.Context, buckets []time.Time, now time.Time) (map[time.Time]int64, error) {
	cursor, err := s.chat.Aggregate(ctx, chatWeekPipeline(buckets, now))
	if err != nil {
		return nil, fmt.Errorf("aggregate chat weeks: %w", err)
	}
	var rows []struct {
		Week     time.Time `bson:"_id"`
		Accounts int64     `bson:"accounts"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode chat weeks: %w", err)
	}
	counts := make(map[time.Time]int64, len(rows))
	for _, row := range rows {
		counts[row.Week.UTC()] = row.Accounts
	}
	return counts, nil
}

func chatWeekPipeline(buckets []time.Time, now time.Time) mongo.Pipeline {
	pipeline := chatBasePipeline(bson.D{{Key: stageLte, Value: now}})
	return append(pipeline,
		bson.D{{Key: stageProject, Value: bson.D{
			{Key: "author", Value: "$" + fieldAuthorID},
			{Key: fieldWeeks, Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: bson.D{{Key: "$literal", Value: buckets}}},
				{Key: "as", Value: keyWeek},
				{Key: "cond", Value: bson.D{{Key: stageAnd, Value: bson.A{
					bson.D{{Key: stageGte, Value: bson.A{"$" + fieldCreatedAt, keyWeekVar}}},
					bson.D{{Key: stageLt, Value: bson.A{"$" + fieldCreatedAt, bson.D{{Key: stageAdd, Value: bson.A{keyWeekVar, millisPerWeek}}}}}},
				}}}},
			}}}},
		}}},
		bson.D{{Key: stageUnwind, Value: "$" + fieldWeeks}},
		bson.D{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: bson.D{{Key: keyWeek, Value: "$" + fieldWeeks}, {Key: "author", Value: "$author"}}},
		}}},
		bson.D{{Key: stageGroup, Value: bson.D{
			{Key: fieldID, Value: "$" + fieldID + "." + keyWeek},
			{Key: fieldAccounts, Value: bson.D{{Key: stageSum, Value: 1}}},
		}}},
	)
}

func (s *MongoStore) chatTotal(ctx context.Context, start, now time.Time) (int64, error) {
	pipeline := chatBasePipeline(bson.D{
		{Key: stageGte, Value: start},
		{Key: stageLte, Value: now},
	})
	pipeline = append(pipeline,
		bson.D{{Key: stageGroup, Value: bson.D{{Key: fieldID, Value: "$" + fieldAuthorID}}}},
		bson.D{{Key: stageCount, Value: "n"}},
	)
	cursor, err := s.chat.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, fmt.Errorf("aggregate chat total: %w", err)
	}
	return firstCount(ctx, cursor)
}

func chatBasePipeline(createdRange bson.D) mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: stageMatch, Value: bson.D{
			{Key: fieldDeleted, Value: bson.D{{Key: "$ne", Value: true}}},
			{Key: fieldCreatedAt, Value: createdRange},
			{Key: fieldAuthorID, Value: bson.D{{Key: stageNin, Value: bson.A{nil, ""}}}},
		}}},
		{{Key: stageLookup, Value: bson.D{
			{Key: keyFrom, Value: collectionCampaigns},
			{Key: "localField", Value: fieldCampaignID},
			{Key: "foreignField", Value: fieldID},
			{Key: "as", Value: fieldCampaign},
		}}},
		{{Key: stageMatch, Value: bson.D{{Key: fieldCampaign + "." + fieldStatus, Value: statusActive}}}},
	}
}

func firstCount(ctx context.Context, cursor *mongo.Cursor) (int64, error) {
	var rows []struct {
		Count int64 `bson:"n"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return 0, fmt.Errorf("decode count: %w", err)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].Count, nil
}

func ratio(numerator, denominator int64) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func ratePointer(numerator, denominator int64) *float64 {
	if denominator == 0 {
		return nil
	}
	value := ratio(numerator, denominator)
	return &value
}
