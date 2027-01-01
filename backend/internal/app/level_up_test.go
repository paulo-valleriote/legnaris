package app_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	generationmocks "legnaris/backend/internal/generation/mocks"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	assistantmocks "legnaris/backend/internal/levelup/assistant/mocks"
	levelupmocks "legnaris/backend/internal/levelup/mocks"
	"legnaris/backend/internal/llmconsent"
	consentmocks "legnaris/backend/internal/llmconsent/mocks"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	levelUpSheetID = "0196e4f2-6a1b-7c3d-8e4f-5a6b7c8d9e11"
	levelUpPath    = "/sheets/" + levelUpSheetID + "/level-up"
	levelUpBody    = `{"locale":"en","request":"protect my allies"}`
)

type levelUpWorld struct {
	enabled  bool
	plan     string
	consent  llmconsent.Record
	level    int
	sheetErr error
	open     bool
	capFull  bool
	refusal  assistant.Refusal
	inserted *assistant.Job
	job      assistant.Job
	jobErr   error
}

func paidWorld() levelUpWorld {
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	return levelUpWorld{
		enabled: true,
		plan:    plan.IDPaid,
		consent: llmconsent.Record{At: &at, Version: llmconsent.Version},
		level:   2,
		refusal: assistant.Allowed,
	}
}

func (w levelUpWorld) service(t *testing.T) *assistant.Service {
	t.Helper()
	store := assistantmocks.NewMockStore(t)
	sheets := levelupmocks.NewMockSheets(t)
	plans := generationmocks.NewMockPlanSource(t)
	tx := generationmocks.NewMockTransactor(t)
	consents := consentmocks.NewMockConsentStore(t)

	plans.EXPECT().PlanOf(mock.Anything, genUserID).Return(plan.Plan{ID: w.plan}, nil).Maybe()
	var stored *sheet.Sheet
	if w.sheetErr == nil {
		stored = &sheet.Sheet{
			ID: levelUpSheetID, OwnerID: genUserID, TemplateID: levelup.TemplateID,
			Data: map[string]any{"identity": map[string]any{"class": "Barbarian", "level": w.level, "species": "Human"}},
		}
	}
	sheets.EXPECT().FetchByID(mock.Anything, levelUpSheetID, genUserID).Return(stored, w.sheetErr).Maybe()
	sheets.EXPECT().Preview(mock.Anything, mock.Anything).Return(map[string]any{"combat": map[string]any{"hp": 30}}, nil).Maybe()
	consents.EXPECT().Fetch(mock.Anything, genUserID).Return(w.consent, nil).Maybe()
	store.EXPECT().HasOpen(mock.Anything, genUserID).Return(w.open, nil).Maybe()
	store.EXPECT().ReserveCap(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(1, !w.capFull, nil).Maybe()
	store.EXPECT().ReserveDaily(mock.Anything, genUserID, mock.Anything, mock.Anything).Return(w.refusal, nil).Maybe()
	store.EXPECT().Insert(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, job assistant.Job) error {
			if w.inserted != nil {
				*w.inserted = job
			}
			return nil
		}).Maybe()
	store.EXPECT().FindOwned(mock.Anything, genUserID, mock.Anything).Return(w.job, w.jobErr).Maybe()
	tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Maybe()

	return assistant.NewService(assistant.Config{Enabled: w.enabled, DailyCap: 100}, assistant.Deps{
		Store:   store,
		Sheets:  sheets,
		Plans:   plans,
		Consent: llmconsent.NewService(consents, nil, nil, nil, nil, nil, nil),
		Tx:      tx,
	}, nil)
}

func levelUpEngine(svc app.LevelUpService, userID string, create, preview ratelimit.Allower) *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	inject := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if userID != "" {
				c.Set(auth.UserIDContextKey, userID)
			}
			return next(c)
		}
	}
	controller := app.NewLevelUpController(svc)
	controller.RegisterRoutes(e.Group("/sheets", inject), create, preview)
	controller.RegisterReadRoutes(e.Group("/level-ups", inject))
	return e
}

func TestLevelUpController_Gates(t *testing.T) {
	old := paidWorld().consent
	old.Version = "4"
	tests := []struct {
		name    string
		given   func(w *levelUpWorld)
		path    string
		body    string
		status  int
		code    apperr.Code
		retries bool
	}{
		{name: "Edge: a disabled feature", given: func(w *levelUpWorld) { w.enabled = false }, status: http.StatusServiceUnavailable, code: apperr.CodeProviderUnavailable},
		{name: "Error: a Free account", given: func(w *levelUpWorld) { w.plan = plan.IDFree }, status: http.StatusForbidden, code: apperr.CodePlanUpgradeRequired},
		{name: "Error: missing consent", given: func(w *levelUpWorld) { w.consent = llmconsent.Record{} }, status: http.StatusForbidden, code: apperr.CodeLLMConsentRequired},
		{name: "Error: old consent", given: func(w *levelUpWorld) { w.consent = old }, status: http.StatusForbidden, code: apperr.CodeLLMConsentRequired},
		{name: "Error: an exhausted quota", given: func(w *levelUpWorld) { w.refusal = assistant.RequestsExhausted }, status: http.StatusTooManyRequests, code: apperr.CodeQuotaExceeded, retries: true},
		{name: "Error: a reached global cap", given: func(w *levelUpWorld) { w.capFull = true }, status: http.StatusServiceUnavailable, code: apperr.CodeGenerationCapReached, retries: true},
		{name: "Error: a sheet of another user", given: func(w *levelUpWorld) { w.sheetErr = apperr.NewError(apperr.CodeNotFound, "sheet not found", nil) }, status: http.StatusNotFound, code: apperr.CodeNotFound},
		{name: "Error: an open job", given: func(w *levelUpWorld) { w.open = true }, status: http.StatusConflict, code: apperr.CodeGenerationInProgress},
		{name: "Error: an unknown locale", body: `{"locale":"fr"}`, status: http.StatusBadRequest, code: apperr.CodeInvalidRequest},
		{name: "Error: invalid JSON", body: `{`, status: http.StatusBadRequest, code: apperr.CodeInvalidJSON},
		{name: "Error: an unknown field", body: `{"locale":"en","extra":1}`, status: http.StatusBadRequest, code: apperr.CodeInvalidJSON},
		{name: "Edge: preview of a disabled feature", given: func(w *levelUpWorld) { w.enabled = false }, path: levelUpPath + "/preview", body: `{}`, status: http.StatusServiceUnavailable, code: apperr.CodeProviderUnavailable},
		{name: "Error: preview on a Free account", given: func(w *levelUpWorld) { w.plan = plan.IDFree }, path: levelUpPath + "/preview", body: `{}`, status: http.StatusForbidden, code: apperr.CodePlanUpgradeRequired},
		{name: "Error: preview with an illegal pick", path: levelUpPath + "/preview", body: `{"picks":{"nope":["x"]}}`, status: http.StatusBadRequest, code: apperr.CodeInvalidRequest},
		{name: "Error: preview with invalid JSON", path: levelUpPath + "/preview", body: `{`, status: http.StatusBadRequest, code: apperr.CodeInvalidJSON},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			world := paidWorld()
			if tc.given != nil {
				tc.given(&world)
			}
			path, body := tc.path, tc.body
			if path == "" {
				path = levelUpPath
			}
			if body == "" {
				body = levelUpBody
			}
			e := levelUpEngine(world.service(t), genUserID, unlimited(), unlimited())

			rec := doJSON(t, e, http.MethodPost, path, body)

			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Equal(t, string(tc.code), decodeErrorBody(t, rec).Error.Code)
			assert.Equal(t, tc.retries, rec.Header().Get("Retry-After") != "")
		})
	}
}

func TestLevelUpController_Answers(t *testing.T) {
	t.Run("Happy path: a level with choices is queued with 202", func(t *testing.T) {
		world := paidWorld()
		var job assistant.Job
		world.inserted = &job
		e := levelUpEngine(world.service(t), genUserID, unlimited(), unlimited())

		rec := doJSON(t, e, http.MethodPost, levelUpPath, levelUpBody)

		require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
		data := dataOf(t, rec)
		assert.NotEmpty(t, data["id"])
		assert.NotContains(t, data, "plan")
		assert.Equal(t, data["id"], job.ID)
		assert.Equal(t, genUserID, job.UserID)
		assert.Equal(t, levelUpSheetID, job.SheetID)
		assert.Equal(t, "en", job.Locale)
		assert.Equal(t, "protect my allies", job.Request)
	})

	t.Run("Edge: a level with no choice answers 200 with the plan and no consent", func(t *testing.T) {
		world := paidWorld()
		world.level = 4
		world.consent = llmconsent.Record{}
		e := levelUpEngine(world.service(t), genUserID, unlimited(), unlimited())

		rec := doJSON(t, e, http.MethodPost, levelUpPath, levelUpBody)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		data := dataOf(t, rec)
		assert.NotContains(t, data, "id")
		assert.Contains(t, data, "plan")
	})

	t.Run("Happy path: a preview answers the plan and the recalculated fields", func(t *testing.T) {
		e := levelUpEngine(paidWorld().service(t), genUserID, unlimited(), unlimited())

		rec := doJSON(t, e, http.MethodPost, levelUpPath+"/preview", `{}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		data := dataOf(t, rec)
		assert.Contains(t, data, "plan")
		assert.Contains(t, data, "derived")
	})

	t.Run("Error: a request without a user is unauthorized on both routes", func(t *testing.T) {
		e := levelUpEngine(nil, "", unlimited(), unlimited())

		for _, path := range []string{levelUpPath, levelUpPath + "/preview"} {
			rec := doJSON(t, e, http.MethodPost, path, `{}`)
			assert.Equal(t, http.StatusUnauthorized, rec.Code, path)
		}
	})

	t.Run("Error: a store failure answers 500 without its cause", func(t *testing.T) {
		world := paidWorld()
		world.sheetErr = errors.New("database password leaked")
		e := levelUpEngine(world.service(t), genUserID, unlimited(), unlimited())

		rec := doJSON(t, e, http.MethodPost, levelUpPath, levelUpBody)

		require.Equal(t, http.StatusInternalServerError, rec.Code, rec.Body.String())
		assert.NotContains(t, rec.Body.String(), "password")
	})

	t.Run("Edge: each route has its own rate limit", func(t *testing.T) {
		once := func() ratelimit.Allower { return ratelimit.New(1, time.Minute, time.Now) }
		e := levelUpEngine(paidWorld().service(t), genUserID, once(), once())

		for _, path := range []string{levelUpPath, levelUpPath + "/preview"} {
			body := levelUpBody
			if strings.HasSuffix(path, "preview") {
				body = `{}`
			}
			require.Less(t, doJSON(t, e, http.MethodPost, path, body).Code, http.StatusBadRequest, path)
			rec := doJSON(t, e, http.MethodPost, path, body)
			assert.Equal(t, http.StatusTooManyRequests, rec.Code, path)
			assert.NotEmpty(t, rec.Header().Get("Retry-After"))
		}
	})
}

func TestLevelUpController_Get(t *testing.T) {
	const jobID = "0196e4f2-6a1b-7c3d-8e4f-5a6b7c8d9e22"
	path := "/level-ups/" + jobID
	succeeded := assistant.Job{
		ID: jobID, SheetID: levelUpSheetID, Status: assistant.StatusSucceeded, Step: assistant.StepChecking,
		ExpiresAt: time.Now().Add(time.Hour),
		Result: &assistant.Result{Class: "Barbarian", From: 2, Advice: []assistant.Advice{{
			ChoiceID:  "subclass",
			Suggested: []string{"barbarian_path_of_the_berserker"},
			Options:   []assistant.Reason{{OptionID: "barbarian_path_of_the_berserker", Text: "because", PassageID: "p1"}},
		}}},
	}

	t.Run("Happy path: a finished job answers its plan and advice", func(t *testing.T) {
		world := paidWorld()
		world.job = succeeded
		e := levelUpEngine(world.service(t), genUserID, unlimited(), unlimited())

		rec := doJSON(t, e, http.MethodGet, path, "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		data := dataOf(t, rec)
		assert.Equal(t, "succeeded", data["status"])
		assert.Equal(t, false, data["stale"])
		assert.Contains(t, data, "plan")
		assert.Contains(t, rec.Body.String(), `"choice_id":"subclass"`)
		assert.Contains(t, rec.Body.String(), `"passage_id":"p1"`)
	})

	tests := []struct {
		name   string
		given  func(w *levelUpWorld)
		status int
		code   apperr.Code
	}{
		{name: "Edge: a disabled feature", given: func(w *levelUpWorld) { w.enabled = false }, status: http.StatusServiceUnavailable, code: apperr.CodeProviderUnavailable},
		{name: "Error: a Free account", given: func(w *levelUpWorld) { w.plan = plan.IDFree }, status: http.StatusForbidden, code: apperr.CodePlanUpgradeRequired},
		{name: "Error: a job of another user", given: func(w *levelUpWorld) { w.jobErr = assistant.ErrNotFound }, status: http.StatusNotFound, code: apperr.CodeNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			world := paidWorld()
			tc.given(&world)
			e := levelUpEngine(world.service(t), genUserID, unlimited(), unlimited())

			rec := doJSON(t, e, http.MethodGet, path, "")

			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Equal(t, string(tc.code), decodeErrorBody(t, rec).Error.Code)
		})
	}

	t.Run("Error: a request without a user is unauthorized", func(t *testing.T) {
		rec := doJSON(t, levelUpEngine(nil, "", unlimited(), unlimited()), http.MethodGet, path, "")

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestRouterWiring_LevelUp(t *testing.T) {
	create, preview := "/v1"+levelUpPath, "/v1"+levelUpPath+"/preview"

	t.Run("Edge: the switch is its own, not the one of generation", func(t *testing.T) {
		h, modules := newWiringEcho(t, map[string]string{"GENERATION_ENABLED": "true", "LEVEL_UP_ENABLED": "false"})
		access, err := modules.Auth.TokenManager.Issue(genUserID)
		require.NoError(t, err)

		for _, path := range []string{create, preview} {
			body := levelUpBody
			if path == preview {
				body = `{}`
			}
			rec := doAuthRequest(t, h, access.Value, http.MethodPost, path, body)
			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
			assert.Equal(t, string(apperr.CodeProviderUnavailable), decodeErrorBody(t, rec).Error.Code)
		}
	})

	t.Run("Edge: with the switch on, a request goes past it to the plan lookup", func(t *testing.T) {
		h, modules := newWiringEcho(t, map[string]string{"LEVEL_UP_ENABLED": "true"})
		access, err := modules.Auth.TokenManager.Issue(genUserID)
		require.NoError(t, err)

		rec := doAuthRequest(t, h, access.Value, http.MethodPost, create, levelUpBody)

		require.Equal(t, http.StatusInternalServerError, rec.Code, rec.Body.String())
	})

	limits := []struct {
		name    string
		path    string
		allowed int
	}{
		{name: "Edge: create allows 5 requests a minute", path: create, allowed: 5},
		{name: "Edge: preview allows 30 requests a minute", path: preview, allowed: 30},
	}
	for _, tc := range limits {
		t.Run(tc.name, func(t *testing.T) {
			h, modules := newWiringEcho(t, nil)
			access, err := modules.Auth.TokenManager.Issue(genUserID)
			require.NoError(t, err)

			for range tc.allowed {
				rec := doAuthRequest(t, h, access.Value, http.MethodPost, tc.path, `{`)
				require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			}
			rec := doAuthRequest(t, h, access.Value, http.MethodPost, tc.path, `{`)
			assert.Equal(t, http.StatusTooManyRequests, rec.Code, rec.Body.String())
		})
	}
}
