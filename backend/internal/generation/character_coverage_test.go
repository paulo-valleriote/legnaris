package generation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var characterCoverageTests = map[string]bool{
	"TestCharacterAbilityScoreImprovements":              true,
	"TestCharacterAlertFeat":                             true,
	"TestCharacterAllClassesAtKeyLevels":                 true,
	"TestCharacterPactMagic":                             true,
	"TestBuildCharacterWizard":                           true,
	"TestCharacterClassResourceCoverage":                 true,
	"TestCharacterClassResources":                        true,
	"TestCharacterFeatEffects":                           true,
	"TestCharacterSpeciesResources":                      true,
	"TestCharacterUnarmoredAndDraconic":                  true,
	"TestCharacterVariantWeightsAndRecharge":             true,
	"TestBuildCharacterClericHasSpellcastingAndFeatures": true,
}

func TestCharacterCoverage(t *testing.T) {
	names := characterCatalogNames()
	seen := map[string]bool{}
	for _, name := range names {
		entry, ok := characterCoverage[name]
		require.True(t, ok, "feature %q has no coverage classification", name)
		seen[name] = true
		switch entry.Category {
		case coverageNumeric, coverageLimited:
			assert.True(t, strings.HasPrefix(entry.Evidence, "Test"), "%s needs a test", name)
			assert.True(t, characterCoverageTests[entry.Evidence], "%s names an unknown test %q", name, entry.Evidence)
		case coverageChoice, coverageNone:
			assert.NotEmpty(t, entry.Evidence, "%s needs a reason", name)
		default:
			t.Errorf("%s has invalid category %q", name, entry.Category)
		}
	}
	for name := range characterCoverage {
		assert.True(t, seen[name], "coverage entry %q is not in the catalog", name)
	}

	raw, err := os.ReadFile(filepath.Join("review", "character_coverage.txt"))
	require.NoError(t, err)
	text := string(raw)
	for _, name := range names {
		assert.Contains(t, text, name)
	}
}

func characterCatalogNames() []string {
	seen := map[string]bool{}
	add := func(name string) {
		if name != "" {
			seen[name] = true
		}
	}
	for _, class := range catalog.MustLoad().Classes {
		for _, level := range class.Levels {
			for _, feature := range level.Features {
				add(feature)
			}
		}
	}
	for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
		for _, feature := range subclass.Features {
			add(feature.Name)
		}
	}
	loadSpecies := catalog.MustLoadSpecies()
	for _, species := range loadSpecies.Species {
		for _, trait := range species.Traits {
			add(trait.Name)
		}
	}
	for _, lineage := range loadSpecies.Lineages {
		for _, trait := range lineage.Traits {
			add(trait.Name)
		}
	}
	for _, feat := range catalog.MustLoadFeats().Feats {
		add(feat.Name)
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	return names
}
