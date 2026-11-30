package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/platform/metrics"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"
	"legnaris/backend/shared/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func newIntegrationRouter(t *testing.T) (http.Handler, *mongo.Database) {
	t.Helper()

	handler, mdb, _ := newIntegrationStack(t, nil)
	return handler, mdb
}

var integrationEnv = map[string]string{
	"JWT_SECRET":                              "integration-test-secret",
	"AUTH_BCRYPT_COST":                        "12",
	"EMAIL_CODE_SECRET":                       "integration-test-code-secret-0123456789",
	"AUTH_DISPOSABLE_EMAIL_CHECK":             "false",
	"AUTH_RATE_LIMIT_ATTEMPTS":                "100000",
	"AUTH_ACCOUNT_RATE_LIMIT_ATTEMPTS":        "100000",
	"SESSION_RATE_LIMIT_ATTEMPTS":             "100000",
	"AUTH_REGISTER_IP_RATE_LIMIT_ATTEMPTS":    "100000",
	"AUTH_REGISTER_EMAIL_RATE_LIMIT_ATTEMPTS": "100000",
	"USER_RATE_LIMIT_ATTEMPTS":                "100000",
}

func newIntegrationStack(t *testing.T, extra map[string]string) (http.Handler, *mongo.Database, *app.Modules) {
	t.Helper()
	return newIntegrationStackWithRegistry(t, extra)
}

func newIntegrationStackAllowingDrafts(t *testing.T) (http.Handler, *mongo.Database) {
	t.Helper()
	handler, mdb, _ := newIntegrationStackWithRegistry(t, nil, template.WithDraftsAllowed(true))
	return handler, mdb
}

func newIntegrationStackWithRegistry(t *testing.T, extra map[string]string, options ...template.RegistryOption) (http.Handler, *mongo.Database, *app.Modules) {
	t.Helper()
	return newIntegrationStackWithPublisher(t, extra, events.NoOp{}, options...)
}

func newIntegrationStackWithPublisher(t *testing.T, extra map[string]string, publisher events.Publisher, options ...template.RegistryOption) (http.Handler, *mongo.Database, *app.Modules) {
	t.Helper()

	for _, overrides := range []map[string]string{integrationEnv, extra} {
		for key, value := range overrides {
			t.Setenv(key, value)
		}
	}

	client := dbtest.Client(t)
	databaseName := dbtest.NewDatabaseName(t)
	t.Setenv("DATABASE_NAME", databaseName)

	log := logger.NewLogger(slog.LevelError)
	env := env.NewEnv(log)

	database := &db.Database{Client: client}
	mdb := dbtest.Adopt(t, client, databaseName)
	ctx := context.Background()

	require.NoError(t, db.EnsureIndexes(ctx, mdb))

	registry, err := template.BuildRegistry(engine.NewFormulaEngine(), options...)
	require.NoError(t, err)

	modules, err := app.NewModules(database, registry, env, auth.NewNopObserver(), auth.NewNopChallengeObserver(), publisher)
	require.NoError(t, err)

	return app.NewRouter(env, modules, metrics.New()), mdb, modules
}

func doRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return doAuthRequest(t, h, "", method, path, body)
}

const integrationPassword = "sup3r-secret"

func newAuthUser(t *testing.T, h http.Handler, mdb *mongo.Database, email, username string) (token string, userID string) {
	t.Helper()

	registerAuthUser(t, h, mdb, email, username)

	loginRec := doRequest(t, h, http.MethodPost, "/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, authPassword))
	require.Equal(t, http.StatusOK, loginRec.Code, loginRec.Body.String())

	var session response.Success[auth.SessionResponse]
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &session))
	require.NotEmpty(t, session.Data.AccessToken)

	return session.Data.AccessToken, jwtSubject(t, session.Data.AccessToken)
}

func jwtSubject(t *testing.T, token string) string {
	t.Helper()

	parts := strings.Split(token, ".")
	require.Len(t, parts, 3, "a JWT has three segments")
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)

	var claims struct {
		Subject string `json:"sub"`
	}
	require.NoError(t, json.Unmarshal(payload, &claims))
	require.NotEmpty(t, claims.Subject)
	return claims.Subject
}

func doAuthRequest(t *testing.T, h http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIntegration_ProtectedRoutesRequireJWT(t *testing.T) {
	h, mdb := newIntegrationRouter(t)

	protected := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/sheets", `{"template_id":"fantasy_v1","kind":"character","sheet_name":"x"}`},
		{http.MethodGet, "/sheets", ""},
		{http.MethodGet, "/sheets/" + missingSheetID, ""},
		{http.MethodPatch, "/sheets/" + missingSheetID, `{"data":{"stats":{"dexterity":12}}}`},
		{http.MethodDelete, "/sheets/" + missingSheetID, ""},
		{http.MethodPost, "/sheets/" + missingSheetID + "/preview", `{"data":{"stats":{"dexterity":12}}}`},
		{http.MethodPost, "/sheets/" + missingSheetID + "/resets/consume", `{"request_id":"01900000-0000-7000-8000-0000000000c1"}`},
		{http.MethodPut, "/sheets/" + missingSheetID + "/layout", `{"layout":{}}`},
		{http.MethodPatch, "/sheets/" + missingSheetID, `{"dice":{}}`},
		{http.MethodGet, "/templates", ""},
		{http.MethodGet, "/templates/fantasy_v1", ""},
		{http.MethodPost, "/templates/fantasy_v1/preview", `{"data":{"stats":{"dexterity":12}}}`},
	}

	for _, tc := range protected {
		rec := doAuthRequest(t, h, "", tc.method, tc.path, tc.body)
		require.Equal(t, http.StatusUnauthorized, rec.Code, "%s %s must be 401 without a token", tc.method, tc.path)

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "UNAUTHORIZED", body.Error.Code)
	}

	count, err := mdb.Collection("sheets").CountDocuments(context.Background(), bson.D{})
	require.NoError(t, err)
	assert.Zero(t, count, "no sheet may be created without a token")

	t.Run("Edge: public routes stay reachable without a token", func(t *testing.T) {
		health := doRequest(t, h, http.MethodGet, "/health", "")
		require.True(t, health.Code == http.StatusOK || health.Code == http.StatusNoContent, "health must stay public")

		mrec := doRequest(t, h, http.MethodGet, "/metrics", "")
		require.Equal(t, http.StatusOK, mrec.Code)

		token, _ := newAuthUser(t, h, mdb, "public@example.com", "public")
		require.NotEmpty(t, token)
	})

	t.Run("Edge: an invalid token is 401", func(t *testing.T) {
		rec := doAuthRequest(t, h, "not-a-jwt", http.MethodGet, "/sheets", "")
		require.Equal(t, http.StatusUnauthorized, rec.Code)

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "UNAUTHORIZED", body.Error.Code)
	})

	t.Run("Happy path: a valid token reaches the normal handler", func(t *testing.T) {
		token, _ := newAuthUser(t, h, mdb, "valid@example.com", "valid")
		rec := doAuthRequest(t, h, token, http.MethodGet, "/templates", "")
		require.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestIntegration_TemplatesList(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "templates-list@example.com", "templates-list")

	rec := doAuthRequest(t, h, token, http.MethodGet, "/templates", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var body response.Success[[]template.TemplateDTO]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Data, 2)

	ids := make([]string, 0, len(body.Data))
	defaults := make([]string, 0, 1)
	for _, tmpl := range body.Data {
		ids = append(ids, tmpl.ID)
		if tmpl.Default {
			defaults = append(defaults, tmpl.ID)
		}
		require.NotNil(t, tmpl.GameSystem)
		assert.Equal(t, "fifth", tmpl.GameSystem.ID)
		assert.Equal(t, "5E", tmpl.GameSystem.Name)
	}
	assert.ElementsMatch(t, []string{"fifth_character_v1", "fifth_stat_block_v1"}, ids)
	assert.Equal(t, []string{"fifth_character_v1"}, defaults)

	character := body.Data[0]
	require.Equal(t, "fifth_character_v1", character.ID)
	assert.Equal(t, "5E Character", character.Name)
	assert.Equal(t, []plan.SheetKind{plan.KindCharacter}, character.Kinds)

	abilities, ok := character.Fields["abilities"]
	require.True(t, ok)
	require.NotNil(t, abilities.Children)

	score := abilities.Children["dexterity"].Children["score"]
	require.NotNil(t, score.Schema)
	assert.Equal(t, "number", score.Schema.Type)
	assert.True(t, score.Schema.IsEditable)
	assert.InDelta(t, 10.0, score.Schema.Default, 1e-9)
	assert.Empty(t, score.Schema.Formula)
}

func TestIntegration_CampaignCreationOffersOnlyTheFifthEditionSystem(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "campaign-scope@example.com", "campaign-scope")

	retired := []struct {
		name string
		body string
	}{
		{name: "Error: the retired fantasy Template cannot start a Campaign", body: `{"name":"The Ember Crown","template_id":"fantasy_v1"}`},
		{name: "Error: an unknown Game system cannot start a Campaign", body: `{"name":"The Ember Crown","game_system":"sixth"}`},
	}
	for _, tc := range retired {
		t.Run(tc.name, func(t *testing.T) {
			rec := doAuthRequest(t, h, token, http.MethodPost, "/campaigns", tc.body)
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())

			var body response.ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, "INVALID_REQUEST", body.Error.Code)
		})
	}

	t.Run("Happy path: the fifth edition Game system is the only offered scope", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPost, "/campaigns", `{"name":"Underdark","game_system":"fifth"}`)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

		var body response.Success[campaign.View]
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.NotNil(t, body.Data.GameSystem)
		assert.Equal(t, "fifth", body.Data.GameSystem.ID)
		assert.Equal(t, "5E", body.Data.GameSystem.Name)
		assert.ElementsMatch(t,
			[]string{"fifth_character_v1", "fifth_stat_block_v1"},
			body.Data.TemplateIDs,
		)
	})
}

func TestIntegration_StaleSignUpFallsBackToTheDefaultTemplate(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "stale-start@example.com", "stale-start")

	rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets",
		`{"template_id":"fantasy_v1","kind":"character","sheet_name":"Hero"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var created response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	assert.Equal(t, "fifth_character_v1", created.Data.TemplateID)
	assert.Equal(t, "character", created.Data.Kind)
}

func TestIntegration_TemplatesFetchByID(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "templates-fetch@example.com", "templates-fetch")

	rec := doAuthRequest(t, h, token, http.MethodGet, "/templates/fantasy_v1", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var body response.Success[template.TemplateDTO]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "fantasy_v1", body.Data.ID)
	assert.Equal(t, []plan.SheetKind{plan.KindCharacter, plan.KindNPC, plan.KindEnemy}, body.Data.Kinds)

	modifiers, ok := body.Data.Fields["modifiers"]
	require.True(t, ok)
	require.NotNil(t, modifiers.Children)

	dexMod := modifiers.Children["dexterityMod"]
	require.NotNil(t, dexMod.Schema)
	assert.False(t, dexMod.Schema.IsEditable)
	assert.Equal(t, "floor((stats_dexterity - rules_modifierBase) / rules_modifierStep)", dexMod.Schema.Formula)
	assert.Equal(t, [][]string{
		{"stats", "dexterity"},
		{"rules", "modifierBase"},
		{"rules", "modifierStep"},
	}, dexMod.Schema.DependsOn)

	assert.Equal(t, []string{
		"identity", "combat", "derived", "attacks", "stats", "modifiers",
		"saves", "skills", "spells", "rules", "config",
	}, templateFieldKeys(t, rec.Body.Bytes()))

	var raw map[string]map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &raw))
	assert.NotContains(t, raw["data"], "suggested_pins")

	require.NotNil(t, body.Data.Dice)
	assert.Equal(t, "1d20 + @.total", body.Data.Dice.Section["skills"])
	assert.Equal(t, "1d20 + @", body.Data.Dice.Section["saves"])
	assert.Equal(t, "1d20 + @.bonus", body.Data.Dice.Section["attacks"])
	assert.Equal(t, "1d20 + @", body.Data.Dice.Row["combat.initiative"])
	assert.Equal(t, "1d20 + modifiers.dexterityMod", body.Data.Dice.Row["stats.dexterity"])
}

func templateFieldKeys(t *testing.T, raw []byte) []string {
	t.Helper()

	decoder := json.NewDecoder(bytes.NewReader(raw))
	_, err := decoder.Token()
	require.NoError(t, err, "payload must open as an object")

	for decoder.More() {
		token, err := decoder.Token()
		require.NoError(t, err)
		key, ok := token.(string)
		require.True(t, ok, "object keys must be strings")
		if key != "data" {
			var skip json.RawMessage
			require.NoError(t, decoder.Decode(&skip))
			continue
		}

		_, err = decoder.Token()
		require.NoError(t, err, "data must open as an object")
		for decoder.More() {
			token, err := decoder.Token()
			require.NoError(t, err)
			key, ok := token.(string)
			require.True(t, ok, "object keys must be strings")
			if key != "fields" {
				var skip json.RawMessage
				require.NoError(t, decoder.Decode(&skip))
				continue
			}

			_, err = decoder.Token()
			require.NoError(t, err, "fields must open as an object")
			keys := []string{}
			for decoder.More() {
				token, err := decoder.Token()
				require.NoError(t, err)
				key, ok := token.(string)
				require.True(t, ok, "field keys must be strings")
				keys = append(keys, key)
				var skip json.RawMessage
				require.NoError(t, decoder.Decode(&skip))
			}
			return keys
		}
		t.Fatal("template payload has no fields object")
	}

	t.Fatal("response has no data envelope")
	return nil
}

func TestIntegration_TemplatesFetchByID_NotFound(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "templates-404@example.com", "templates-404")

	rec := doAuthRequest(t, h, token, http.MethodGet, "/templates/unknown", "")
	require.Equal(t, http.StatusNotFound, rec.Code)

	var body response.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "NOT_FOUND", body.Error.Code)
	assert.Equal(t, "template not found", body.Error.Message)
}

func TestIntegration_BootDoesNotCreateTemplateCollection(t *testing.T) {
	_, mdb := newIntegrationRouter(t)

	names, err := mdb.ListCollectionNames(context.Background(), bson.D{})
	require.NoError(t, err)
	assert.NotContains(t, names, "template")
}

func TestIntegration_Sheets_CreateFetchPatch(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, userID := newAuthUser(t, h, mdb, "sheets-cfp@example.com", "sheets-cfp")

	created := createFantasySheet(t, h, mdb, token, userID, "character", "Test Sheet")

	sheetID := created.ID
	require.NotEmpty(t, sheetID)
	assert.Equal(t, "fantasy_v1", created.TemplateID)
	assert.Equal(t, "Test Sheet", created.Name)

	stats, ok := created.Data["stats"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 10.0, stats["dexterity"], 1e-9)
	assert.InDelta(t, 10.0, stats["constitution"], 1e-9)

	derived, ok := created.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 10.0, derived["armorClass"], 1e-9)
	assert.InDelta(t, 10.0, derived["passiveAwareness"], 1e-9)

	identity, ok := created.Data["identity"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Test Sheet", identity["characterName"])

	skillsData, ok := created.Data["skills"].(map[string]any)
	require.True(t, ok)
	stealth, ok := skillsData["stealth"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 0.0, stealth["total"], 1e-9)

	fetchRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+sheetID, "")
	require.Equal(t, http.StatusOK, fetchRec.Code)

	var fetched response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(fetchRec.Body.Bytes(), &fetched))
	assert.Equal(t, sheetID, fetched.Data.ID)
	assert.Equal(t, "fantasy_v1", fetched.Data.TemplateID)

	fetchedDerived, ok := fetched.Data.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 10.0, fetchedDerived["armorClass"], 1e-9)

	patchRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"stats":{"dexterity":16}}}`)
	require.Equal(t, http.StatusOK, patchRec.Code)

	var patched response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(patchRec.Body.Bytes(), &patched))

	modifiers, ok := patched.Data["modifiers"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 3.0, modifiers["dexterityMod"], 1e-9)

	patchedDerived, ok := patched.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 13.0, patchedDerived["armorClass"], 1e-9)

	patchedSkills, ok := patched.Data["skills"].(map[string]any)
	require.True(t, ok)
	patchedStealth, ok := patchedSkills["stealth"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 3.0, patchedStealth["total"], 1e-9)
}

func TestIntegration_Sheets_CalibrationAndTextUpdates(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, userID := newAuthUser(t, h, mdb, "sheets-calib@example.com", "sheets-calib")

	created := createFantasySheet(t, h, mdb, token, userID, "character", "Calibration")
	sheetID := created.ID

	rulesRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"rules":{"modifierBase":12}}}`)
	require.Equal(t, http.StatusOK, rulesRec.Code)

	var rulesPatched response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(rulesRec.Body.Bytes(), &rulesPatched))

	modifiers, ok := rulesPatched.Data["modifiers"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, -1.0, modifiers["dexterityMod"], 1e-9)

	saves, ok := rulesPatched.Data["saves"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, -1.0, saves["dexterity"], 1e-9)

	skillsData, ok := rulesPatched.Data["skills"].(map[string]any)
	require.True(t, ok)
	stealth, ok := skillsData["stealth"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, -1.0, stealth["total"], 1e-9)

	derived, ok := rulesPatched.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 9.0, derived["armorClass"], 1e-9)
	assert.InDelta(t, 9.0, derived["passiveAwareness"], 1e-9)

	flagRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"config":{"saveDexterityProf":1}}}`)
	require.Equal(t, http.StatusOK, flagRec.Code)

	var flagPatched response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(flagRec.Body.Bytes(), &flagPatched))
	flagSaves, ok := flagPatched.Data["saves"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 1.0, flagSaves["dexterity"], 1e-9)

	textRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"identity":{"characterName":"Aldric"}}}`)
	require.Equal(t, http.StatusOK, textRec.Code)

	fetchRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+sheetID, "")
	require.Equal(t, http.StatusOK, fetchRec.Code)

	var fetched response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(fetchRec.Body.Bytes(), &fetched))
	fetchedIdentity, ok := fetched.Data.Data["identity"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Aldric", fetchedIdentity["characterName"])

	fetchedRules, ok := fetched.Data.Data["rules"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 12.0, fetchedRules["modifierBase"], 1e-9)
}

func TestIntegration_Sheets_ExclusiveOptions(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, userID := newAuthUser(t, h, mdb, "sheets-exclusive@example.com", "sheets-exclusive")

	created := createFantasySheet(t, h, mdb, token, userID, "character", "Exclusive")
	sheetID := created.ID

	statsRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"stats":{"dexterity":14,"constitution":12}}}`)
	require.Equal(t, http.StatusOK, statsRec.Code)

	conRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"config":{"acUsesCon":1}}}`)
	require.Equal(t, http.StatusOK, conRec.Code)

	var conPatched response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(conRec.Body.Bytes(), &conPatched))
	conDerived, ok := conPatched.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 11.0, conDerived["armorClass"], 1e-9, "armor class must follow the active constitution option")

	fetchRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+sheetID, "")
	require.Equal(t, http.StatusOK, fetchRec.Code)

	var fetched response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(fetchRec.Body.Bytes(), &fetched))
	config, ok := fetched.Data.Data["config"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 0.0, config["acUsesDex"], 1e-9, "the dexterity sibling must be stored as zero")
	assert.InDelta(t, 1.0, config["acUsesCon"], 1e-9)

	bothRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"config":{"acUsesDex":1,"acUsesCon":1}}}`)
	require.Equal(t, http.StatusBadRequest, bothRec.Code)

	var body response.ErrorResponse
	require.NoError(t, json.Unmarshal(bothRec.Body.Bytes(), &body))
	assert.Equal(t, "INVALID_REQUEST", body.Error.Code)

	nonNumericRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"config":{"acUsesDex":"1"}}}`)
	require.Equal(t, http.StatusBadRequest, nonNumericRec.Code)

	var nonNumericBody response.ErrorResponse
	require.NoError(t, json.Unmarshal(nonNumericRec.Body.Bytes(), &nonNumericBody))
	assert.Equal(t, "INVALID_REQUEST", nonNumericBody.Error.Code)
}

func TestIntegration_Sheets_NestingDepthLimit(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "sheets-depth@example.com", "sheets-depth")

	createRec := doAuthRequest(t, h, token, http.MethodPost, "/sheets", `{"template_id":"fantasy_v1","kind":"character","sheet_name":"Deep"}`)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var created response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	sheetID := created.Data.ID

	deep := any(1.0)
	for i := 0; i < maputils.MaxNestingDepth+1; i++ {
		deep = map[string]any{"level": deep}
	}
	deepBodyBytes, err := json.Marshal(map[string]any{"data": deep})
	require.NoError(t, err)

	deepRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, string(deepBodyBytes))
	require.Equal(t, http.StatusBadRequest, deepRec.Code)

	var deepBody response.ErrorResponse
	require.NoError(t, json.Unmarshal(deepRec.Body.Bytes(), &deepBody))
	assert.Equal(t, "INVALID_REQUEST", deepBody.Error.Code)
}

func TestIntegration_Sheets_Preview(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, userID := newAuthUser(t, h, mdb, "sheets-preview@example.com", "sheets-preview")

	created := createFantasySheet(t, h, mdb, token, userID, "character", "Preview")
	sheetID := created.ID

	previewRec := doAuthRequest(t, h, token, http.MethodPost, "/sheets/"+sheetID+"/preview", `{"data":{"stats":{"dexterity":16}}}`)
	require.Equal(t, http.StatusOK, previewRec.Code)

	var previewed response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(previewRec.Body.Bytes(), &previewed))

	previewModifiers, ok := previewed.Data["modifiers"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 3.0, previewModifiers["dexterityMod"], 1e-9)
	previewDerived, ok := previewed.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 13.0, previewDerived["armorClass"], 1e-9)

	fetchedRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+sheetID, "")
	require.Equal(t, http.StatusOK, fetchedRec.Code)

	var fetched response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(fetchedRec.Body.Bytes(), &fetched))
	fetchedStats, ok := fetched.Data.Data["stats"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 10.0, fetchedStats["dexterity"], 1e-9)
	fetchedDerived, ok := fetched.Data.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 10.0, fetchedDerived["armorClass"], 1e-9)

	patchRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+sheetID, `{"data":{"stats":{"dexterity":16}}}`)
	require.Equal(t, http.StatusOK, patchRec.Code)

	var patched response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(patchRec.Body.Bytes(), &patched))
	assert.Equal(t, patched.Data, previewed.Data)
}

func TestIntegration_Templates_Preview(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "templates-preview@example.com", "templates-preview")

	previewRec := doAuthRequest(t, h, token, http.MethodPost, "/templates/fantasy_v1/preview", `{"data":{"stats":{"dexterity":16}}}`)
	require.Equal(t, http.StatusOK, previewRec.Code)

	var previewed response.Success[map[string]any]
	require.NoError(t, json.Unmarshal(previewRec.Body.Bytes(), &previewed))

	modifiers, ok := previewed.Data["modifiers"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 3.0, modifiers["dexterityMod"], 1e-9)
	derived, ok := previewed.Data["derived"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 13.0, derived["armorClass"], 1e-9)

	malformedRec := doAuthRequest(t, h, token, http.MethodPost, "/templates/Fantasy-V1/preview", `{"data":{"stats":{"dexterity":12}}}`)
	require.Equal(t, http.StatusBadRequest, malformedRec.Code)

	var malformedBody response.ErrorResponse
	require.NoError(t, json.Unmarshal(malformedRec.Body.Bytes(), &malformedBody))
	assert.Equal(t, "INVALID_REQUEST", malformedBody.Error.Code)

	unknownRec := doAuthRequest(t, h, token, http.MethodPost, "/templates/unknown_template/preview", `{"data":{"stats":{"dexterity":12}}}`)
	require.Equal(t, http.StatusNotFound, unknownRec.Code)

	var unknownBody response.ErrorResponse
	require.NoError(t, json.Unmarshal(unknownRec.Body.Bytes(), &unknownBody))
	assert.Equal(t, "NOT_FOUND", unknownBody.Error.Code)
}

func TestIntegration_ErrorStatusMapping(t *testing.T) {
	h, mdb := newIntegrationRouter(t)

	token, _ := newAuthUser(t, h, mdb, "err-map@example.com", "err-map")

	assertErrorBody := func(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
		t.Helper()
		require.Equal(t, status, rec.Code)
		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, code, body.Error.Code)
		assert.NotEmpty(t, body.Error.Message)
	}

	t.Run("GET /sheets/:id missing returns 404", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+missingSheetID, "")
		assertErrorBody(t, rec, http.StatusNotFound, "NOT_FOUND")

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "sheet not found", body.Error.Message)
	})

	t.Run("GET with malformed sheet ID returns 400 INVALID_REQUEST", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/not-a-uuid", "")
		assertErrorBody(t, rec, http.StatusBadRequest, "INVALID_REQUEST")

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, sheet.MsgSheetIDInvalid, body.Error.Message)
	})

	t.Run("GET /templates/:id with malformed ID returns 400 INVALID_REQUEST", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodGet, "/templates/Fantasy-V1", "")
		assertErrorBody(t, rec, http.StatusBadRequest, "INVALID_REQUEST")

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "template id is not a valid slug", body.Error.Message)
	})

	t.Run("POST /sheets with malformed template_id returns 400 INVALID_REQUEST", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets", `{"template_id":"Fantasy-V1","kind":"character","sheet_name":"x"}`)
		assertErrorBody(t, rec, http.StatusBadRequest, "INVALID_REQUEST")

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "template id is not a valid slug", body.Error.Message)
	})

	t.Run("POST /sheets with unknown template returns 404", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets", `{"template_id":"unknown_template","kind":"character","sheet_name":"x"}`)
		assertErrorBody(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("PATCH /sheets/:id missing returns 404", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+missingSheetID, `{"data":{"stats":{"dexterity":12}}}`)
		assertErrorBody(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("PATCH with unknown field returns 400 UNKNOWN_FIELD", func(t *testing.T) {
		ownerToken, _ := newAuthUser(t, h, mdb, "err-map-unknown@example.com", "err-map-unknown")
		createRec := doAuthRequest(t, h, ownerToken, http.MethodPost, "/sheets", `{"template_id":"fifth_character_v1","kind":"character","sheet_name":"Err Map"}`)
		require.Equal(t, http.StatusCreated, createRec.Code)
		var created response.Success[sheet.SheetDTO]
		require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))

		rec := doAuthRequest(t, h, ownerToken, http.MethodPatch, "/sheets/"+created.Data.ID, `{"data":{"stats":{"not_exists":1}}}`)
		assertErrorBody(t, rec, http.StatusBadRequest, "UNKNOWN_FIELD")
	})

	t.Run("PATCH on non-editable field returns 400 INVALID_REQUEST", func(t *testing.T) {
		ownerToken, _ := newAuthUser(t, h, mdb, "err-map-nonedit@example.com", "err-map-nonedit")
		createRec := doAuthRequest(t, h, ownerToken, http.MethodPost, "/sheets", `{"template_id":"fifth_character_v1","kind":"character","sheet_name":"Err Map 2"}`)
		require.Equal(t, http.StatusCreated, createRec.Code)
		var created response.Success[sheet.SheetDTO]
		require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))

		rec := doAuthRequest(t, h, ownerToken, http.MethodPatch, "/sheets/"+created.Data.ID, `{"data":{"identity":{"proficiencyBonus":99}}}`)
		assertErrorBody(t, rec, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("POST with invalid JSON body returns 400 INVALID_JSON", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets", `{"template_id":`)
		assertErrorBody(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("POST with unknown field in body returns 400 INVALID_JSON", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets", `{"template_id":"fantasy_v1","kind":"character","sheet_name":"x","bogus":1}`)
		assertErrorBody(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("POST with trailing JSON returns 400 UNKNOWN_FIELD", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets", `{"template_id":"fantasy_v1","kind":"character","sheet_name":"x"} {}`)
		assertErrorBody(t, rec, http.StatusBadRequest, "UNKNOWN_FIELD")
	})
}

func TestIntegration_MetricsRecordsErrorStatus(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "metrics-status@example.com", "metrics-status")

	rec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+missingSheetID, "")
	require.Equal(t, http.StatusNotFound, rec.Code)

	mrec := doRequest(t, h, http.MethodGet, "/metrics", "")
	require.Equal(t, http.StatusOK, mrec.Code)

	assert.Contains(
		t,
		mrec.Body.String(),
		`legnaris_http_requests_total{method="GET",path="/sheets/:id",status="404"}`,
	)
}

func TestIntegration_Sheets_Ownership(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	ctx := context.Background()

	tokenA, userA := newAuthUser(t, h, mdb, "owner-a@example.com", "owner-a")
	tokenB, userB := newAuthUser(t, h, mdb, "owner-b@example.com", "owner-b")
	require.NotEqual(t, userA, userB)

	createRec := doAuthRequest(t, h, tokenA, http.MethodPost, "/sheets", `{"template_id":"fantasy_v1","kind":"character","sheet_name":"A sheet"}`)
	require.Equal(t, http.StatusCreated, createRec.Code, createRec.Body.String())

	var created response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	sheetID := created.Data.ID
	require.NotEmpty(t, sheetID)

	assert.NotContains(t, createRec.Body.String(), "owner_id")
	assert.NotContains(t, createRec.Body.String(), userA)

	var storedBefore sheet.Sheet
	require.NoError(t, mdb.Collection("sheets").
		FindOne(ctx, bson.D{{Key: "_id", Value: sheetID}}).
		Decode(&storedBefore))

	t.Run("Happy path: GET /sheets returns the owner's sheet and 404 for another user", func(t *testing.T) {
		mineRec := doAuthRequest(t, h, tokenA, http.MethodGet, "/sheets", "")
		require.Equal(t, http.StatusOK, mineRec.Code)

		var mine response.Success[sheet.SheetDTO]
		require.NoError(t, json.Unmarshal(mineRec.Body.Bytes(), &mine))
		assert.Equal(t, sheetID, mine.Data.ID)
		assert.Equal(t, "A sheet", mine.Data.Name)

		noneRec := doAuthRequest(t, h, tokenB, http.MethodGet, "/sheets", "")
		require.Equal(t, http.StatusNotFound, noneRec.Code)

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(noneRec.Body.Bytes(), &body))
		assert.Equal(t, "NOT_FOUND", body.Error.Code)
	})

	t.Run("Error: a second create for the same owner is 409 SHEET_LIMIT_REACHED", func(t *testing.T) {
		rec := doAuthRequest(t, h, tokenA, http.MethodPost, "/sheets", `{"template_id":"fantasy_v1","kind":"character","sheet_name":"Second"}`)
		require.Equal(t, http.StatusConflict, rec.Code)

		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "SHEET_LIMIT_REACHED", body.Error.Code)

		count, err := mdb.Collection("sheets").CountDocuments(ctx, bson.D{{Key: "owner_id", Value: userA}})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count, "the limit must leave exactly one sheet for the owner")
	})

	t.Run("Error: B's operations on A's sheet are 404 and mutate nothing", func(t *testing.T) {
		ops := []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/sheets/" + sheetID, ""},
			{http.MethodPatch, "/sheets/" + sheetID, `{"data":{"identity":{"characterName":"Hijacked"}}}`},
			{http.MethodDelete, "/sheets/" + sheetID, ""},
			{http.MethodPost, "/sheets/" + sheetID + "/preview", `{"data":{"stats":{"dexterity":20}}}`},
			{http.MethodPut, "/sheets/" + sheetID + "/layout", `{"layout":{"pinned":["stats.dexterity"]}}`},
			{http.MethodPatch, "/sheets/" + sheetID, `{"dice":{"row":{"stats.dexterity":null}}}`},
		}

		for _, op := range ops {
			rec := doAuthRequest(t, h, tokenB, op.method, op.path, op.body)
			require.Equal(t, http.StatusNotFound, rec.Code, "%s %s must be 404 for a foreign owner", op.method, op.path)

			var body response.ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, "NOT_FOUND", body.Error.Code)
		}

		var storedAfter sheet.Sheet
		require.NoError(t, mdb.Collection("sheets").
			FindOne(ctx, bson.D{{Key: "_id", Value: sheetID}}).
			Decode(&storedAfter))
		assert.Equal(t, storedBefore.Data, storedAfter.Data, "a foreign request must not change the stored data")
	})

	t.Run("Happy path: the owner's delete returns 204 then every read is 404", func(t *testing.T) {
		rec := doAuthRequest(t, h, tokenA, http.MethodDelete, "/sheets/"+sheetID, "")
		require.Equal(t, http.StatusNoContent, rec.Code)

		getRec := doAuthRequest(t, h, tokenA, http.MethodGet, "/sheets/"+sheetID, "")
		require.Equal(t, http.StatusNotFound, getRec.Code)

		mineRec := doAuthRequest(t, h, tokenA, http.MethodGet, "/sheets", "")
		require.Equal(t, http.StatusNotFound, mineRec.Code)

		secondDelete := doAuthRequest(t, h, tokenA, http.MethodDelete, "/sheets/"+sheetID, "")
		require.Equal(t, http.StatusNotFound, secondDelete.Code)
	})
}

func TestIntegration_CanonicalEmail(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	ctx := context.Background()

	const canonical = "player@example.com"
	registerBody := fmt.Sprintf(
		`{"email":%q,"username":"player","password":%q}`,
		"  Player One <Player@Example.COM>  ",
		integrationPassword,
	)

	registerRec := doRequest(t, h, http.MethodPost, "/auth/register", registerBody)
	require.Equal(t, http.StatusCreated, registerRec.Code, registerRec.Body.String())

	var issued response.Success[auth.ChallengeIssued]
	require.NoError(t, json.Unmarshal(registerRec.Body.Bytes(), &issued))
	assert.NotEmpty(t, issued.Data.ChallengeID)

	var stored bson.M
	require.NoError(t, mdb.Collection("users").FindOne(ctx, bson.D{{Key: "email", Value: canonical}}).Decode(&stored))
	assert.NotEmpty(t, stored["_id"])
	assert.NotContains(t, stored, "email_verified_at", "registration must not backfill a verification timestamp")

	verifyRec := doRequest(t, h, http.MethodPost, verifyRoute,
		`{"challenge_id":"`+issued.Data.ChallengeID+`","code":"`+codeForChallenge(t, mdb, issued.Data.ChallengeID)+`"}`)
	require.Equal(t, http.StatusOK, verifyRec.Code, verifyRec.Body.String())

	duplicateRec := doRequest(
		t,
		h,
		http.MethodPost,
		"/auth/register",
		fmt.Sprintf(`{"email":%q,"username":"other","password":%q}`, "PLAYER@example.com", integrationPassword),
	)
	require.Equal(t, http.StatusCreated, duplicateRec.Code, duplicateRec.Body.String())

	var duplicateBody response.Success[auth.ChallengeIssued]
	require.NoError(t, json.Unmarshal(duplicateRec.Body.Bytes(), &duplicateBody))
	assert.NotEmpty(t, duplicateBody.Data.ChallengeID, "a duplicate answers like a first registration")
	assert.NotEqual(t, issued.Data.ChallengeID, duplicateBody.Data.ChallengeID)

	count, err := mdb.Collection("users").CountDocuments(ctx, bson.D{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), count, "one mailbox must stay one account")

	loginRec := doRequest(
		t,
		h,
		http.MethodPost,
		"/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, "Another Name <player@example.com>", integrationPassword),
	)
	require.Equal(t, http.StatusOK, loginRec.Code, loginRec.Body.String())

	var loginSession response.Success[auth.SessionResponse]
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginSession))
	assert.Equal(t, stored["_id"], jwtSubject(t, loginSession.Data.AccessToken))

	legacyID := "01900000-0000-7000-8000-0000000000aa"
	_, err = mdb.Collection("users").InsertOne(ctx, bson.M{
		"_id":           legacyID,
		"email":         "Legacy@Example.COM",
		"username":      "legacy",
		"password_hash": "bcrypt-hash",
	})
	require.NoError(t, err)

	require.NoError(t, db.EnsureIndexes(ctx, mdb))

	var legacy bson.M
	require.NoError(t, mdb.Collection("users").FindOne(ctx, bson.D{{Key: "_id", Value: legacyID}}).Decode(&legacy))
	assert.NotContains(t, legacy, "email_verified_at", "the boot path must not backfill a legacy document")
	assert.Equal(t, "Legacy@Example.COM", legacy["email"], "the boot path must not rewrite a legacy address")
}
