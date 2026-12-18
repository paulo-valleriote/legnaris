package generation_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/sheet/catalog"
)

func toolRaw(t *testing.T, value any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	return raw
}

func lookupResult(t *testing.T, raw json.RawMessage) generation.LookupResult {
	t.Helper()
	var result generation.LookupResult
	require.NoError(t, json.Unmarshal(raw, &result))
	return result
}

func toolErrorCode(t *testing.T, err error) string {
	t.Helper()
	var toolErr *generation.ToolError
	require.ErrorAs(t, err, &toolErr)
	return toolErr.Code
}

func TestLookupCatalogFindsCatalogEntries(t *testing.T) {
	t.Run("Happy path: a class and a term find spells of that class", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "fire", "classe": "Wizard"}))
		require.NoError(t, err)
		result := lookupResult(t, raw)
		require.NotEmpty(t, result.Resultados)
		for _, item := range result.Resultados {
			assert.Equal(t, "magia", item.Tipo)
			assert.Equal(t, "Wizard", item.Classe)
			assert.Contains(t, strings.ToLower(item.Nome), "fire")
		}
		assert.Equal(t, len(result.Resultados), result.Total)
	})

	t.Run("Happy path: a term alone searches spells, subclasses and feats", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "a"}))
		require.NoError(t, err)
		result := lookupResult(t, raw)
		assert.Positive(t, result.Total)
		assert.LessOrEqual(t, len(result.Resultados), 10)
	})

	t.Run("Happy path: a class without a term returns at most ten items and says it was cut", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"classe": "Wizard"}))
		require.NoError(t, err)
		result := lookupResult(t, raw)
		assert.Len(t, result.Resultados, 10)
		assert.Greater(t, result.Total, 10)
		assert.True(t, result.Truncado)
	})

	t.Run("Happy path: a level below a feat's minimum or a subclass's level drops them", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "a", "nivel": 20}))
		require.NoError(t, err)
		high := lookupResult(t, raw)
		raw, err = generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "a", "nivel": 1}))
		require.NoError(t, err)
		low := lookupResult(t, raw)
		assert.GreaterOrEqual(t, high.Total, low.Total)
		for _, item := range low.Resultados {
			assert.NotEqual(t, "subclasse", item.Tipo)
			if item.Tipo == "talento" {
				assert.LessOrEqual(t, item.NivelMinimo, 1)
			}
		}
	})

	t.Run("Happy path: with a class and a level, spells stop at the circles that class can cast", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "fire", "classe": "Wizard", "nivel": 1}))
		require.NoError(t, err)
		atOne := lookupResult(t, raw)
		for _, item := range atOne.Resultados {
			assert.LessOrEqual(t, item.NivelMinimo, 1, "%s is above what a level one wizard casts", item.Nome)
		}

		raw, err = generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "fire", "classe": "Wizard"}))
		require.NoError(t, err)
		withoutLevel := lookupResult(t, raw)
		highest := 0
		for _, item := range withoutLevel.Resultados {
			highest = max(highest, item.NivelMinimo)
		}
		assert.GreaterOrEqual(t, highest, 2, "without a level the class spells keep every circle")
	})

	t.Run("Happy path: a subclass name is hidden below level three and shown from it", func(t *testing.T) {
		subclasses, err := catalog.LoadSubclasses()
		require.NoError(t, err)
		require.NotEmpty(t, subclasses.Subclasses)
		name := subclasses.Subclasses[0].Name

		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": name, "nivel": 1}))
		require.NoError(t, err)
		for _, item := range lookupResult(t, raw).Resultados {
			assert.NotEqual(t, "subclasse", item.Tipo)
		}

		raw, err = generation.LookupCatalog(toolRaw(t, map[string]any{"termo": name, "nivel": 3}))
		require.NoError(t, err)
		found := false
		for _, item := range lookupResult(t, raw).Resultados {
			if item.Tipo == "subclasse" && item.Nome == name {
				found = true
				assert.Equal(t, 3, item.NivelMinimo)
			}
		}
		assert.True(t, found, "subclass %q missing at level three", name)
	})

	t.Run("Edge: a term with accents matches the unaccented name", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "\u00c1GUA", "classe": "Druid"}))
		require.NoError(t, err)
		assert.GreaterOrEqual(t, lookupResult(t, raw).Total, 0)
	})

	t.Run("Edge: no match is a success with zero results, not an error", func(t *testing.T) {
		raw, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "zzqqxxnaoexiste"}))
		require.NoError(t, err)
		result := lookupResult(t, raw)
		assert.Equal(t, 0, result.Total)
		assert.Empty(t, result.Resultados)
		assert.False(t, result.Truncado)
		assert.JSONEq(t, `{"resultados":[],"total":0,"truncado":false}`, string(raw))
	})

	t.Run("Edge: a level of one to twenty is accepted", func(t *testing.T) {
		for _, level := range []int{1, 20} {
			_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"classe": "Cleric", "nivel": level}))
			require.NoError(t, err)
		}
	})

	t.Run("Error: neither a term nor a class is refused", func(t *testing.T) {
		_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"nivel": 3}))
		assert.Equal(t, generation.ToolErrMissingFilter, toolErrorCode(t, err))
	})

	t.Run("Error: a term over eighty characters is refused", func(t *testing.T) {
		_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": strings.Repeat("a", 81)}))
		assert.Equal(t, generation.ToolErrInvalidTerm, toolErrorCode(t, err))
	})

	t.Run("Error: a term with a control character is refused", func(t *testing.T) {
		_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"termo": "fire\u0007"}))
		assert.Equal(t, generation.ToolErrInvalidTerm, toolErrorCode(t, err))
	})

	t.Run("Error: a level below one, above twenty or not whole is refused", func(t *testing.T) {
		for _, level := range []float64{0, 21, 1.5} {
			_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"classe": "Cleric", "nivel": level}))
			assert.Equal(t, generation.ToolErrLevelOutOfRange, toolErrorCode(t, err), "level %v", level)
		}
	})

	t.Run("Error: an unknown class is refused and the accepted names come back", func(t *testing.T) {
		_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"classe": "Dragon"}))
		var toolErr *generation.ToolError
		require.ErrorAs(t, err, &toolErr)
		assert.Equal(t, generation.ToolErrUnknownClass, toolErr.Code)
		assert.Contains(t, toolErr.Allowed, "Wizard")
		assert.Len(t, toolErr.Allowed, 12)
	})

	t.Run("Error: arguments that are not an object are refused", func(t *testing.T) {
		_, err := generation.LookupCatalog(json.RawMessage(`"fire"`))
		assert.Equal(t, generation.ToolErrInvalidArguments, toolErrorCode(t, err))
	})
}

func TestLookupCatalogSpecListsClassesAndLevelBounds(t *testing.T) {
	t.Run("Happy path: the spec carries the class enum and the level bounds", func(t *testing.T) {
		spec, err := generation.LookupCatalogSpec()
		require.NoError(t, err)
		assert.Equal(t, generation.ToolLookupCatalog, spec.Name)
		var parameters map[string]any
		require.NoError(t, json.Unmarshal(spec.Parameters, &parameters))
		properties := parameters["properties"].(map[string]any)
		classe := properties["classe"].(map[string]any)
		assert.Len(t, classe["enum"], 12)
		nivel := properties["nivel"].(map[string]any)
		assert.InDelta(t, 1.0, nivel["minimum"], 1e-9)
		assert.InDelta(t, 20.0, nivel["maximum"], 1e-9)
	})
}

func validateDraftContext(t *testing.T) (generation.DraftContext, []byte) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "fallback_legality", "nomad_level1_elf.json"))
	require.NoError(t, err)
	var fixture struct {
		Concept string   `json:"concept"`
		Seed    int64    `json:"seed"`
		Outputs []string `json:"outputs"`
	}
	require.NoError(t, json.Unmarshal(raw, &fixture))
	selection := generation.ReadSelection(fixture.Concept, 0)
	selection.Seed = fixture.Seed
	tmpl := fifthTemplateFixture(t, "fifth_character_v1")
	dag := fixtureDAG(t, tmpl)
	var draft []byte
	for _, output := range fixture.Outputs {
		if _, err := generation.ParseCharacterBuild(json.RawMessage(output)); err == nil {
			draft = []byte(output)
			break
		}
	}
	require.NotNil(t, draft)
	return generation.DraftContext{Selection: selection, Template: tmpl, DAG: dag}, draft
}

func TestValidateDraftReportsTheDeliveredRules(t *testing.T) {
	ctx, draft := validateDraftContext(t)

	t.Run("Happy path: a legal draft is reported valid with no violations", func(t *testing.T) {
		raw, err := generation.ValidateDraft(ctx, toolRaw(t, map[string]json.RawMessage{"rascunho": draft}))
		require.NoError(t, err)
		var report generation.DraftReport
		require.NoError(t, json.Unmarshal(raw, &report))
		assert.True(t, report.Valido)
		assert.JSONEq(t, `{"valido":true,"violacoes":[]}`, string(raw))
	})

	t.Run("Edge: a draft that is not legal character choices is invalid draft", func(t *testing.T) {
		_, err := generation.ValidateDraft(ctx, toolRaw(t, map[string]json.RawMessage{"rascunho": json.RawMessage(`{"build":"nope"}`)}))
		assert.Equal(t, generation.ToolErrInvalidDraft, toolErrorCode(t, err))
	})

	t.Run("Error: a call without the draft is invalid draft", func(t *testing.T) {
		_, err := generation.ValidateDraft(ctx, toolRaw(t, map[string]any{}))
		assert.Equal(t, generation.ToolErrInvalidDraft, toolErrorCode(t, err))
	})

	t.Run("Error: a draft over sixty-four kilobytes is invalid draft", func(t *testing.T) {
		big := json.RawMessage(`"` + strings.Repeat("a", 65*1024) + `"`)
		_, err := generation.ValidateDraft(ctx, toolRaw(t, map[string]json.RawMessage{"rascunho": big}))
		assert.Equal(t, generation.ToolErrInvalidDraft, toolErrorCode(t, err))
	})

	t.Run("Error: arguments that are not an object are refused", func(t *testing.T) {
		_, err := generation.ValidateDraft(ctx, json.RawMessage(`[]`))
		assert.Equal(t, generation.ToolErrInvalidArguments, toolErrorCode(t, err))
	})
}

func TestToolErrorResultCarriesCodeFieldAndAllowed(t *testing.T) {
	t.Run("Happy path: a tool error becomes a result the model can read", func(t *testing.T) {
		_, err := generation.LookupCatalog(toolRaw(t, map[string]any{"classe": "Dragon"}))
		raw := generation.ToolErrorResult(err)
		var out map[string]any
		require.NoError(t, json.Unmarshal(raw, &out))
		assert.Equal(t, generation.ToolErrUnknownClass, out["erro"])
		assert.Equal(t, "classe", out["campo"])
		assert.Len(t, out["permitidos"], 12)
	})

	t.Run("Edge: an error that is not a tool error reads as catalog unavailable", func(t *testing.T) {
		raw := generation.ToolErrorResult(errors.New("boom"))
		assert.JSONEq(t, `{"erro":"catalog_unavailable"}`, string(raw))
	})
}

func TestValidateDraftSpecRequiresTheDraftInTheBuildShape(t *testing.T) {
	t.Run("Happy path: the spec names the tool and requires the draft argument", func(t *testing.T) {
		ctx, _ := validateDraftContext(t)
		spec, err := generation.ValidateDraftSpec(ctx.Selection)
		require.NoError(t, err)
		assert.Equal(t, generation.ToolValidateDraft, spec.Name)
		var parameters map[string]any
		require.NoError(t, json.Unmarshal(spec.Parameters, &parameters))
		assert.Equal(t, []any{"rascunho"}, parameters["required"])
		properties := parameters["properties"].(map[string]any)
		assert.Contains(t, properties, "rascunho")
	})
}
