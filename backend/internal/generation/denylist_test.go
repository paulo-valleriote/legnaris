package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"

	"github.com/stretchr/testify/assert"
)

func TestContainsDeniedTerm(t *testing.T) {
	denylist := []string{"Forgotten Realms", "", "D&D"}
	cases := []struct {
		name, text, term string
		denylist         []string
		denied           bool
	}{
		{"Happy path: a term in any case", "Lost in the forgotten REALMS.", "Forgotten Realms", denylist, true},
		{"Edge: a term with punctuation", "A D&D classic", "D&D", denylist, true},
		{"Edge: a term inside a longer word", "unforgotten realmsway", "", denylist, false},
		{"Edge: no text", "", "", denylist, false},
		{"Edge: no denylist", "Forgotten Realms", "", nil, false},
		{"Edge: an empty term denies nothing", "anything", "", []string{""}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			term, denied := generation.ContainsDeniedTerm(tc.text, tc.denylist)
			assert.Equal(t, tc.denied, denied)
			assert.Equal(t, tc.term, term)
		})
	}
}
