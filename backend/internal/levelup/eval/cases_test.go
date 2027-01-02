package eval_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/eval"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const casesPath = "../../../../evals/levelup/cases.json"

func TestCases(t *testing.T) {
	t.Run("Error: a missing file, an unknown field or no case", func(t *testing.T) {
		for _, content := range []string{"", `[{"id":"a","clas":"Bard"}]`, `[]`} {
			path := filepath.Join(t.TempDir(), "cases.json")
			if content != "" {
				require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			}
			_, err := eval.LoadCases(path)
			assert.Error(t, err, content)
		}
	})
	t.Run("Happy path: every case has choices, across the 12 classes and both locales", func(t *testing.T) {
		cases, err := eval.LoadCases(casesPath)
		require.NoError(t, err)
		registry, err := template.BuildRegistry(engine.NewFormulaEngine())
		require.NoError(t, err)
		classes, locales, ids := map[string]bool{}, map[string]bool{}, map[string]bool{}
		for _, c := range cases {
			stored, err := eval.BuildSheet(registry, c)
			require.NoError(t, err, c.ID)
			sheets := eval.NewSheets(registry, stored, logger.NewLogger(100))
			plan, err := levelup.NewService(sheets).Simulate(context.Background(), levelup.Command{SheetID: eval.SheetID, OwnerID: eval.OwnerID})
			require.NoError(t, err, c.ID)
			assert.NotEmpty(t, plan.Plan.Choices, c.ID)
			assert.Empty(t, plan.Plan.Unsupported, c.ID)
			classes[c.Class], locales[c.Locale], ids[c.ID] = true, true, true
		}
		assert.Len(t, cases, 48)
		assert.Len(t, ids, 48)
		assert.Len(t, classes, 12)
		assert.Equal(t, map[string]bool{"en": true, "pt-BR": true}, locales)
	})
}
