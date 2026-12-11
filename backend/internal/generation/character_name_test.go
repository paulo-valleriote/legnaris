package generation_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
)

func TestParseCharacterOrderName(t *testing.T) {
	const order = `"order":["strength","dexterity","constitution","intelligence","wisdom","charisma"]`
	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "Happy path: a name with two letters is accepted", raw: `{"name":"Al",` + order + `}`},
		{name: "Happy path: a name with a space and surrounding blanks is accepted", raw: `{"name":"  Ina Sa ",` + order + `}`},
		{name: "Edge: a name made only of punctuation is rejected", raw: `{"name":",",` + order + `}`, wantErr: true},
		{name: "Edge: a blank name is rejected", raw: `{"name":"   ",` + order + `}`, wantErr: true},
		{name: "Error: a name with a single letter is rejected", raw: `{"name":"A.",` + order + `}`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := generation.ParseCharacterOrder(json.RawMessage(tc.raw))
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, "name:")
		})
	}
}
