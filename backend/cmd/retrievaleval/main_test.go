package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	for _, test := range []struct {
		name  string
		raw   string
		want  []string
		valid bool
	}{
		{"Happy path: one line per language", `[{"entry_id":"spell/fireball","en":"Fireball","pt":"qqqq"}]`, []string{"en: 1/1 in the first 5 (100.0%)", "pt: 0/1 in the first 5 (0.0%), missed: spell/fireball"}, true},
		{"Error: an entry with no passage", `[{"entry_id":"spell/nope","en":"a","pt":"b"}]`, nil, false},
		{"Error: a missing language", `[{"entry_id":"spell/fireball","en":"a","pt":" "}]`, nil, false},
		{"Error: a blank English question", `[{"entry_id":"spell/fireball","en":" ","pt":"b"}]`, nil, false},
		{"Error: an empty list", `[]`, nil, false},
		{"Error: not JSON", `[`, nil, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "intents.json")
			require.NoError(t, os.WriteFile(path, []byte(test.raw), 0o600))
			var out strings.Builder

			err := run(context.Background(), options{intents: path}, &out)

			assert.Equal(t, test.valid, err == nil, "%v", err)
			for _, want := range test.want {
				assert.Contains(t, out.String(), want)
			}
		})
	}

	t.Run("Error: no file", func(t *testing.T) {
		assert.Error(t, run(context.Background(), options{intents: filepath.Join(t.TempDir(), "absent.json")}, &strings.Builder{}))
	})
}
