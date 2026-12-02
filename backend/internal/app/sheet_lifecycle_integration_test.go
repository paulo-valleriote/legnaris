package app_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_SheetLifecycle(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	token, _ := newAuthUser(t, h, mdb, "sheet-lifecycle@example.com", "sheet-lifecycle")

	catalogRec := doAuthRequest(t, h, token, http.MethodGet, "/templates", "")
	require.Equal(t, http.StatusOK, catalogRec.Code, catalogRec.Body.String())

	var catalog response.Success[[]template.TemplateDTO]
	require.NoError(t, json.Unmarshal(catalogRec.Body.Bytes(), &catalog))

	characterTemplateID := ""
	statBlockTemplateID := ""
	for _, tmpl := range catalog.Data {
		switch tmpl.ID {
		case "fifth_character_v1":
			characterTemplateID = tmpl.ID
		case "fifth_stat_block_v1":
			statBlockTemplateID = tmpl.ID
		}
	}
	require.NotEmpty(t, characterTemplateID, "the catalog must offer the 5E character template")
	require.NotEmpty(t, statBlockTemplateID, "the catalog must offer the 5E stat block template")

	character := createFifthSheet(t, h, token, characterTemplateID, "character", "Aria")

	editRec := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+character.ID,
		`{"data":{"identity":{"level":5},"abilities":{"strength":{"score":16}}}}`)
	require.Equal(t, http.StatusOK, editRec.Code, editRec.Body.String())

	fetched := fetchFifthSheet(t, h, token, character.ID)
	assert.InDelta(t, 5.0, nestedNumber(t, fetched.Data, "identity", "level"), 1e-9)
	assert.InDelta(t, 16.0, nestedNumber(t, fetched.Data, "abilities", "strength", "score"), 1e-9)
	assert.InDelta(t, 3.0, nestedNumber(t, fetched.Data, "abilities", "strength", "mod"), 1e-9)

	exportRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+character.ID+"/export", "")
	require.Equal(t, http.StatusOK, exportRec.Code, exportRec.Body.String())
	characterExport := exportRec.Body.Bytes()

	characterImport := doAuthRequest(t, h, token, http.MethodPost, "/sheets/import", string(characterExport))
	require.Equal(t, http.StatusConflict, characterImport.Code, characterImport.Body.String())
	assert.Contains(t, characterImport.Body.String(), "SHEET_LIMIT_REACHED")
	assert.Contains(t, characterImport.Body.String(), `"kind":"character"`)
	assert.Contains(t, characterImport.Body.String(), `"limit":1`)

	npc := createFifthSheet(t, h, token, statBlockTemplateID, "npc", "Brom the Ooze")
	npcEdit := doAuthRequest(t, h, token, http.MethodPatch, "/sheets/"+npc.ID,
		`{"data":{"identity":{"challengeRating":5},"hitPoints":{"count":3,"size":8}}}`)
	require.Equal(t, http.StatusOK, npcEdit.Code, npcEdit.Body.String())

	npcFetched := fetchFifthSheet(t, h, token, npc.ID)
	assert.InDelta(t, 5.0, nestedNumber(t, npcFetched.Data, "identity", "challengeRating"), 1e-9)
	assert.InDelta(t, 3.0, nestedNumber(t, npcFetched.Data, "hitPoints", "count"), 1e-9)
	assert.InDelta(t, 8.0, nestedNumber(t, npcFetched.Data, "hitPoints", "size"), 1e-9)

	npcExportRec := doAuthRequest(t, h, token, http.MethodGet, "/sheets/"+npc.ID+"/export", "")
	require.Equal(t, http.StatusOK, npcExportRec.Code, npcExportRec.Body.String())

	npcImportRec := doAuthRequest(t, h, token, http.MethodPost, "/sheets/import", npcExportRec.Body.String())
	require.Equal(t, http.StatusCreated, npcImportRec.Code, npcImportRec.Body.String())

	var imported response.Success[sheet.SheetDTO]
	require.NoError(t, json.Unmarshal(npcImportRec.Body.Bytes(), &imported))
	assert.Equal(t, "Brom the Ooze", imported.Data.Name)
	assert.Equal(t, statBlockTemplateID, imported.Data.TemplateID)
	assert.Equal(t, "npc", imported.Data.Kind)

	importedRead := fetchFifthSheet(t, h, token, imported.Data.ID)
	assert.Equal(t, imported.Data.ID, importedRead.ID)
	assert.Equal(t, imported.Data.Name, importedRead.Name)
	assert.Equal(t, imported.Data.TemplateID, importedRead.TemplateID)
	assert.Equal(t, imported.Data.Kind, importedRead.Kind)
	assert.InDelta(t, 5.0, nestedNumber(t, importedRead.Data, "identity", "challengeRating"), 1e-9)
	assert.InDelta(t, 3.0, nestedNumber(t, importedRead.Data, "hitPoints", "count"), 1e-9)
	assert.InDelta(t, 8.0, nestedNumber(t, importedRead.Data, "hitPoints", "size"), 1e-9)
}
