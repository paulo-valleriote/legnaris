package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecode(t *testing.T) {
	const head = `{"version":"srd-5.2.1+1","license":"cc-by-4.0","passages":[`
	const good = `{"id":"feat/alert","entry_id":"feat/alert","kind":"feat","name":"Alert","page":87,"text":"x"}`
	for _, test := range []struct {
		name  string
		raw   string
		valid bool
	}{
		{"Happy path: one complete passage", head + good + `]}`, true},
		{"Edge: no passages", head + `]}`, true},
		{"Error: not JSON", `{`, false},
		{"Error: another license", `{"version":"srd-5.2.1+1","license":"own"}`, false},
		{"Error: another catalog version", `{"version":"srd-5.2.1+2","license":"cc-by-4.0"}`, false},
		{"Error: repeated id", head + good + `,` + good + `]}`, false},
		{"Error: malformed id", head + `{"id":"Feat Alert","entry_id":"feat/alert","name":"Alert","page":1,"text":"x"}]}`, false},
		{"Error: empty text", head + `{"id":"feat/alert","entry_id":"feat/alert","name":"Alert","page":1,"text":""}]}`, false},
		{"Error: no page", head + `{"id":"feat/alert","entry_id":"feat/alert","name":"Alert","text":"x"}]}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := decode([]byte(test.raw))
			assert.Equal(t, test.valid, err == nil, "%v", err)
		})
	}
}
