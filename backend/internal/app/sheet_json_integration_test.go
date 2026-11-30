package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/response"
)

func exportedSheet(t *testing.T, h http.Handler, token string) (http.Header, []byte) {
	t.Helper()
	created := createFifthSheet(t, h, token, "fifth_stat_block_v1", "npc", "Brom the Ooze")
	rec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+created.ID+"/export", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return rec.Header(), rec.Body.Bytes()
}

func TestIntegration_SheetExportImport(t *testing.T) {
	h, mdb, _ := newIntegrationStack(t, nil)
	token, userID := newAuthUser(t, h, mdb, "export-import@example.com", "export-import")

	header, body := exportedSheet(t, h, token)
	assert.Equal(t, "application/json; charset=utf-8", header.Get("Content-Type"))
	disposition := header.Get("Content-Disposition")
	assert.Contains(t, disposition, `filename="brom-the-ooze.json"`)
	assert.Contains(t, disposition, "filename*=UTF-8''Brom%20the%20Ooze.json")

	var exported map[string]any
	require.NoError(t, json.Unmarshal(body, &exported))
	assert.InDelta(t, 1.0, exported["schema_version"], 1e-9)
	exportSheet := exported["sheet"].(map[string]any)
	assert.Equal(t, "fifth_stat_block_v1", exportSheet["template_id"])
	assert.Equal(t, "npc", exportSheet["kind"])
	assert.Equal(t, "Brom the Ooze", exportSheet["name"])
	for _, forbidden := range []string{"id", "owner_id", "campaign_id", "version", "layout_version", "last_reset_request_id"} {
		assert.NotContains(t, exportSheet, forbidden)
	}
	require.NotNil(t, exportSheet["data"])
	require.NotNil(t, exportSheet["dice"])

	ownerID := userID
	before, err := mdb.Collection("sheets").CountDocuments(t.Context(), bson.M{"owner_id": ownerID})
	require.NoError(t, err)

	importRec := doAuthRequest(t, h, token, http.MethodPost, "/sheets/import", string(body))
	require.Equal(t, http.StatusCreated, importRec.Code, importRec.Body.String())
	var imported response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(importRec.Body.Bytes(), &imported))
	require.NotEmpty(t, imported.Data.ID)
	require.NoError(t, idgen.Validate(imported.Data.ID), "the import must return a canonical UUID v7")
	assert.Equal(t, "Brom the Ooze", imported.Data.Name)
	assert.Equal(t, "fifth_stat_block_v1", imported.Data.TemplateID)
	assert.Equal(t, "npc", imported.Data.Kind)
	assert.Nil(t, imported.Data.CampaignID)
	after, err := mdb.Collection("sheets").CountDocuments(t.Context(), bson.M{"owner_id": ownerID})
	require.NoError(t, err)
	assert.Equal(t, before+1, after)

	readRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+imported.Data.ID, "")
	require.Equal(t, http.StatusOK, readRec.Code, readRec.Body.String())
	var read response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(readRec.Body.Bytes(), &read))
	assert.Equal(t, imported.Data.ID, read.Data.ID)
	assert.Equal(t, imported.Data.Name, read.Data.Name)
	assert.Equal(t, imported.Data.TemplateID, read.Data.TemplateID)
	assert.Equal(t, imported.Data.Kind, read.Data.Kind)
	assert.Equal(t, imported.Data.Data, read.Data.Data)

	listRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/owned?kind=npc", "")
	require.Equal(t, http.StatusOK, listRec.Code, listRec.Body.String())
	var listed response.Success[[]sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &listed))
	require.NotEmpty(t, listed.Data)
	assert.Equal(t, imported.Data.ID, listed.Data[0].ID, "the imported sheet must be listed first")

	myRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets", "")
	require.Equal(t, http.StatusOK, myRec.Code, myRec.Body.String())
	var mine response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(myRec.Body.Bytes(), &mine))
	assert.Equal(t, imported.Data.ID, mine.Data.ID, "your sheet picks the most recently updated one")

	otherToken, _ := newAuthUser(t, h, mdb, "export-other@example.com", "export-other")
	otherRec := doAuthRequest(t, h, otherToken, http.MethodGet, "/sheets/"+imported.Data.ID+"/export", "")
	assert.Equal(t, http.StatusNotFound, otherRec.Code)
}

func TestIntegration_SheetImportErrors(t *testing.T) {
	h, mdb, _ := newIntegrationStack(t, nil)
	token, userID := newAuthUser(t, h, mdb, "import-errors@example.com", "import-errors")
	_, base := exportedSheet(t, h, token)

	decode := func(t *testing.T) map[string]any {
		t.Helper()
		var body map[string]any
		require.NoError(t, json.Unmarshal(base, &body))
		return body
	}
	marshal := func(t *testing.T, body map[string]any) string {
		t.Helper()
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		return string(raw)
	}
	sheetOf := func(body map[string]any) map[string]any {
		return body["sheet"].(map[string]any)
	}

	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{name: "Error: a missing schema version", body: func() string {
			b := decode(t)
			delete(b, "schema_version")
			return marshal(t, b)
		}(), status: http.StatusBadRequest, code: "INVALID_REQUEST"},
		{name: "Error: an unsupported schema version", body: func() string {
			b := decode(t)
			b["schema_version"] = 2
			return marshal(t, b)
		}(), status: http.StatusUnprocessableEntity, code: "SHEET_IMPORT_SCHEMA_UNSUPPORTED"},
		{name: "Error: an unknown envelope field", body: func() string {
			b := decode(t)
			b["extra"] = 1
			return marshal(t, b)
		}(), status: http.StatusBadRequest, code: "INVALID_JSON"},
		{name: "Error: an unknown sheet field", body: func() string {
			b := decode(t)
			sheetOf(b)["extra"] = 1
			return marshal(t, b)
		}(), status: http.StatusBadRequest, code: "INVALID_JSON"},
		{name: "Error: an unavailable template", body: func() string {
			b := decode(t)
			sheetOf(b)["template_id"] = "missing_template"
			return marshal(t, b)
		}(), status: http.StatusUnprocessableEntity, code: "TEMPLATE_MISMATCH"},
		{name: "Error: a retired template cannot start a new sheet", body: func() string {
			b := decode(t)
			sheetOf(b)["template_id"] = "fantasy_v1"
			return marshal(t, b)
		}(), status: http.StatusUnprocessableEntity, code: "TEMPLATE_MISMATCH"},
		{name: "Error: a kind the template refuses", body: func() string {
			b := decode(t)
			sheetOf(b)["kind"] = "character"
			return marshal(t, b)
		}(), status: http.StatusUnprocessableEntity, code: "SHEET_KIND_MISMATCH"},
		{name: "Error: an empty name", body: func() string {
			b := decode(t)
			sheetOf(b)["name"] = "   "
			return marshal(t, b)
		}(), status: http.StatusUnprocessableEntity, code: "SHEET_NAME_INVALID"},
		{name: "Error: an unknown data field", body: func() string {
			b := decode(t)
			sheetOf(b)["data"].(map[string]any)["no_such_field"] = 1
			return marshal(t, b)
		}(), status: http.StatusBadRequest, code: "UNKNOWN_FIELD"},
		{name: "Error: an unknown layout section", body: func() string {
			b := decode(t)
			sheetOf(b)["layout"] = map[string]any{"section_order": []string{"no_such_section"}, "pinned": []string{}}
			return marshal(t, b)
		}(), status: http.StatusBadRequest, code: "INVALID_REQUEST"},
		{name: "Error: a malformed dice override", body: func() string {
			b := decode(t)
			sheetOf(b)["dice"] = map[string]any{"section": map[string]string{"no_such_section": "1d20"}, "row": map[string]string{}}
			return marshal(t, b)
		}(), status: http.StatusBadRequest, code: "INVALID_REQUEST"},
		{name: "Error: the body over 1 MiB", body: `{"blob":"` + strings.Repeat("a", 1<<20) + `"}`, status: http.StatusBadRequest, code: "INVALID_JSON"},
	}

	before, err := mdb.Collection("sheets").CountDocuments(t.Context(), bson.M{"owner_id": userID})
	require.NoError(t, err)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets/import", tc.body)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tc.code)
			after, err := mdb.Collection("sheets").CountDocuments(t.Context(), bson.M{"owner_id": userID})
			require.NoError(t, err)
			assert.Equal(t, before, after, "a refused import writes nothing")
		})
	}
}

func TestIntegration_SheetImportPlanLimit(t *testing.T) {
	h, mdb, _ := newIntegrationStack(t, nil)
	token, _ := newAuthUser(t, h, mdb, "import-limit@example.com", "import-limit")
	_, body := exportedSheet(t, h, token)
	createFifthSheet(t, h, token, "fifth_stat_block_v1", "npc", "Second Ooze")

	rec := doAuthRequest(t, h, token, http.MethodPost, "/sheets/import", string(body))
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "SHEET_LIMIT_REACHED")
	assert.Contains(t, rec.Body.String(), `"limit":2`)
	assert.Contains(t, rec.Body.String(), `"kind":"npc"`)
}
