package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/app"
	authmocks "legnaris/backend/internal/auth/mocks"
	campaignmocks "legnaris/backend/internal/campaign/mocks"
	"legnaris/backend/internal/generation"
	llmconsentmocks "legnaris/backend/internal/llmconsent/mocks"
	sheetmocks "legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/shared/apperr"
	sharedjson "legnaris/backend/shared/json"
)

type stubGenerationService struct{}

func (stubGenerationService) Create(context.Context, generation.CreateCommand) (string, error) {
	return "", nil
}

func (stubGenerationService) Fetch(context.Context, string, string) (generation.View, error) {
	return generation.View{}, nil
}

func (stubGenerationService) Accept(context.Context, generation.AcceptCommand) (generation.AcceptResult, error) {
	return generation.AcceptResult{}, nil
}

func (stubGenerationService) Discard(context.Context, string, string) error {
	return nil
}

type noopFunnelObserver struct{}

func (noopFunnelObserver) HomeVisited()    {}
func (noopFunnelObserver) HomeCTAClicked() {}

func newPayloadRouter(t *testing.T) http.Handler {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	e.Use(withOwner(campaignTestUserID))

	authSvc := authmocks.NewMockService(t)
	authController := app.NewAuthController(authSvc)
	authGroup := e.Group("/auth")
	authGroup.POST("/register", authController.Register)
	authGroup.POST("/login", authController.Login)
	authGroup.DELETE("/me", authController.DeleteAccount)
	challengeController := app.NewChallengeController(authSvc, nil)
	authGroup.POST("/challenge/verify", challengeController.Verify)
	authGroup.POST("/challenge/resend", challengeController.Resend)

	sheetController := app.NewSheetController(sheetmocks.NewMockService(t))
	sheetController.RegisterRoutes(e.Group("/sheets"))
	sheetController.RegisterTemplatePreviewRoute(e.Group("/templates"))

	app.NewCampaignController(campaignmocks.NewMockService(t)).
		RegisterRoutes(e.Group("/campaigns"), passThroughMiddleware)

	app.NewGenerationController(stubGenerationService{}).
		RegisterRoutes(e.Group("/generations"), unlimited(), unlimited())

	app.NewLLMConsentController(llmconsentmocks.NewMockService(t)).
		RegisterRoutes(e.Group("/me/llm-consent"))

	e.POST("/funnel/home", app.NewFunnelController(noopFunnelObserver{}).Home)
	return e
}

type payloadRoute struct {
	label        string
	method       string
	path         string
	base         string
	wrong        string
	optionalBody bool
}

func payloadRoutes() []payloadRoute {
	const sheetID = "01900000-0000-7000-8000-0000000000ee"
	const challengeID = "01900000-0000-7000-8000-0000000000bb"
	return []payloadRoute{
		{
			label: "Edge: auth register", method: http.MethodPost, path: "/auth/register",
			base:  `{"email":"player@example.com","username":"player","password":"password1"}`,
			wrong: `{"email":42,"username":"player","password":"password1"}`,
		},
		{
			label: "Edge: auth login", method: http.MethodPost, path: "/auth/login",
			base:  `{"email":"player@example.com","password":"password1"}`,
			wrong: `{"email":42,"password":"password1"}`,
		},
		{
			label: "Edge: auth challenge verify", method: http.MethodPost, path: "/auth/challenge/verify",
			base:  `{"challenge_id":"` + challengeID + `","code":"042917"}`,
			wrong: `{"challenge_id":42,"code":"042917"}`,
		},
		{
			label: "Edge: auth challenge resend", method: http.MethodPost, path: "/auth/challenge/resend",
			base:  `{"challenge_id":"` + challengeID + `"}`,
			wrong: `{"challenge_id":42}`,
		},
		{
			label: "Edge: auth delete account", method: http.MethodDelete, path: "/auth/me",
			base:  `{"challenge_id":"` + challengeID + `","code":"042917"}`,
			wrong: `{"challenge_id":42,"code":"042917"}`,
		},
		{
			label: "Edge: sheet create", method: http.MethodPost, path: "/sheets",
			base:  `{"template_id":"dnd5e","kind":"character","sheet_name":"Aria"}`,
			wrong: `{"template_id":42,"kind":"character","sheet_name":"Aria"}`,
		},
		{
			label: "Edge: sheet patch", method: http.MethodPatch, path: "/sheets/" + sheetID,
			base:  `{"data":{"identity.name":"Aria"}}`,
			wrong: `{"data":[]}`,
		},
		{
			label: "Edge: sheet preview", method: http.MethodPost, path: "/sheets/" + sheetID + "/preview",
			base:  `{"data":{"identity.name":"Aria"}}`,
			wrong: `{"data":[]}`,
		},
		{
			label: "Edge: sheet layout", method: http.MethodPut, path: "/sheets/" + sheetID + "/layout",
			base:  `{"layout":{"section_order":[],"pinned":[]}}`,
			wrong: `{"layout":[]}`,
		},
		{
			label: "Edge: sheet reset", method: http.MethodPost, path: "/sheets/" + sheetID + "/resets/long-rest",
			base:  `{"request_id":"` + sheetID + `"}`,
			wrong: `{"request_id":42}`,
		},
		{
			label: "Edge: template preview", method: http.MethodPost, path: "/templates/dnd5e/preview",
			base:  `{"data":{"identity.name":"Aria"}}`,
			wrong: `{"data":[]}`,
		},
		{
			label: "Edge: campaign create", method: http.MethodPost, path: "/campaigns",
			base:  `{"name":"Curse of Strahd","game_system":"fifth"}`,
			wrong: `{"name":42,"game_system":"fifth"}`,
		},
		{
			label: "Edge: campaign join", method: http.MethodPost, path: "/campaigns/join",
			base:  `{"code":"abcdefghijklmnopqrstuvwx"}`,
			wrong: `{"code":42}`,
		},
		{
			label: "Edge: campaign invite preview", method: http.MethodPost, path: "/campaigns/invite/abcdefghijklmnopqrstuvwx/preview",
			base:         `{"password":"password1"}`,
			wrong:        `{"password":42}`,
			optionalBody: true,
		},
		{
			label: "Edge: campaign password", method: http.MethodPut, path: "/campaigns/" + challengeID + "/password",
			base:  `{"password":"password1"}`,
			wrong: `{"password":42}`,
		},
		{
			label: "Edge: campaign character", method: http.MethodPut, path: "/campaigns/" + challengeID + "/character",
			base:  `{"sheet_id":"` + sheetID + `"}`,
			wrong: `{"sheet_id":42}`,
		},
		{
			label: "Edge: campaign npc", method: http.MethodPut, path: "/campaigns/" + challengeID + "/npcs",
			base:  `{"sheet_id":"` + sheetID + `"}`,
			wrong: `{"sheet_id":42}`,
		},
		{
			label: "Edge: generation create", method: http.MethodPost, path: "/generations",
			base:  `{"template_id":"dnd5e","kind":"character","concept":"A brave fighter with a sword"}`,
			wrong: `{"template_id":"dnd5e","kind":"character","concept":42}`,
		},
		{
			label: "Edge: generation accept", method: http.MethodPost, path: "/generations/" + challengeID + "/accept",
			base:  `{"sheet_name":"Aria","values":{"identity.name":"Aria"}}`,
			wrong: `{"sheet_name":"Aria","values":[]}`,
		},
		{
			label: "Edge: llm consent", method: http.MethodPut, path: "/me/llm-consent",
			base:  `{"version":"3"}`,
			wrong: `{"version":[]}`,
		},
		{
			label: "Edge: funnel home", method: http.MethodPost, path: "/funnel/home",
			base:  `{"event":"visit"}`,
			wrong: `{"event":42}`,
		},
	}
}

func withUnknownField(body string) string {
	return `{"spoof":1,` + strings.TrimPrefix(body, "{")
}

func TestPayloadValidation_RejectsMalformedBodies(t *testing.T) {
	router := newPayloadRouter(t)
	oversize := `{"blob":"` + strings.Repeat("a", sharedjson.MaxBodySize+1) + `"}`
	cases := []struct {
		name string
		body string
		code apperr.Code
	}{
		{name: "Edge: empty body", body: "", code: apperr.CodeInvalidJSON},
		{name: "Error: malformed JSON", body: `{"`, code: apperr.CodeInvalidJSON},
		{name: "Error: unknown field", body: "", code: apperr.CodeInvalidJSON},
		{name: "Error: wrong field type", body: "", code: apperr.CodeInvalidJSON},
		{name: "Error: trailing data", body: "", code: apperr.CodeUnknownField},
		{name: "Error: body over 1 MiB", body: oversize, code: apperr.CodeInvalidJSON},
	}
	for _, route := range payloadRoutes() {
		t.Run(route.label, func(t *testing.T) {
			for _, tc := range cases {
				if tc.name == "Edge: empty body" && route.optionalBody {
					continue
				}
				body := tc.body
				switch tc.name {
				case "Error: unknown field":
					body = withUnknownField(route.base)
				case "Error: wrong field type":
					body = route.wrong
				case "Error: trailing data":
					body = route.base + `{"extra":1}`
				}
				req := httptest.NewRequestWithContext(t.Context(), route.method, route.path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				require.GreaterOrEqual(t, rec.Code, 400, "%s: %s", tc.name, rec.Body.String())
				require.Less(t, rec.Code, 500, "%s: %s", tc.name, rec.Body.String())
				assert.Equal(t, string(tc.code), campaignErrorCode(t, rec), "%s: %s", tc.name, rec.Body.String())
			}
		})
	}
}

func TestPayloadValidation_FunnelRejectsUnknownEvent(t *testing.T) {
	rec := doJSON(t, newPayloadRouter(t).(*echo.Echo), http.MethodPost, "/funnel/home", `{"event":"nope"}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, string(apperr.CodeInvalidRequest), campaignErrorCode(t, rec))
}
