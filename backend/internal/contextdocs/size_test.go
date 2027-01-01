package contextdocs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/contextdocs"
)

func TestCheckSizes(t *testing.T) {
	limit := contextdocs.DocumentSizeLimit
	ceiling := limit + 100
	exceptions := map[string]int64{"context/admin.md": ceiling}

	tests := []struct {
		name    string
		sizes   map[string]int64
		want    []contextdocs.SizeViolation
		message string
	}{
		{name: "Edge: no documents", sizes: nil},
		{name: "Edge: an empty document", sizes: map[string]int64{"context/dice.md": 0}},
		{name: "Edge: exactly the limit passes", sizes: map[string]int64{"context/dice.md": limit}},
		{
			name:    "Error: one byte above the limit",
			sizes:   map[string]int64{"context/dice.md": limit + 1},
			want:    []contextdocs.SizeViolation{{Path: "context/dice.md", Size: limit + 1, Limit: limit}},
			message: "shorten it or split it",
		},
		{
			name: "Error: every sized location is covered, in path order",
			sizes: map[string]int64{
				"docs/design/sheet.md": limit + 1, "context/sheets/api.md": limit + 1,
				"context.md": limit + 1, "DESIGN.md": limit + 1,
			},
			want: []contextdocs.SizeViolation{
				{Path: "DESIGN.md", Size: limit + 1, Limit: limit},
				{Path: "context.md", Size: limit + 1, Limit: limit},
				{Path: "context/sheets/api.md", Size: limit + 1, Limit: limit},
				{Path: "docs/design/sheet.md", Size: limit + 1, Limit: limit},
			},
		},
		{name: "Edge: other documents and files are not limited", sizes: map[string]int64{"README.md": limit * 4, "context/paths.yaml": limit * 4}},
		{name: "Happy path: a document at its ceiling passes", sizes: map[string]int64{"context/admin.md": ceiling}},
		{
			name:    "Error: one byte above its ceiling",
			sizes:   map[string]int64{"context/admin.md": ceiling + 1},
			want:    []contextdocs.SizeViolation{{Path: "context/admin.md", Size: ceiling + 1, Limit: ceiling}},
			message: "above its limit",
		},
		{name: "Happy path: a document under its ceiling passes", sizes: map[string]int64{"context/admin.md": ceiling - 1}},
		{name: "Edge: one byte above the common limit still passes under a ceiling", sizes: map[string]int64{"context/admin.md": limit + 1}},
		{
			name:    "Error: a listed document well within the common limit",
			sizes:   map[string]int64{"context/admin.md": 0},
			want:    []contextdocs.SizeViolation{{Path: "context/admin.md", Size: 0, Limit: ceiling}},
			message: "remove it from",
		},
		{
			name:    "Error: a listed document now within the common limit",
			sizes:   map[string]int64{"context/admin.md": limit},
			want:    []contextdocs.SizeViolation{{Path: "context/admin.md", Size: limit, Limit: ceiling}},
			message: "remove it from",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := contextdocs.CheckSizes(tc.sizes, exceptions)
			assert.Equal(t, tc.want, got)
			if tc.message != "" {
				require.NotEmpty(t, got)
				assert.Contains(t, got[0].String(), tc.message)
			}
		})
	}
}

func TestParseSizeAllowlist(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    map[string]int64
		wantErr bool
	}{
		{name: "Edge: empty file", data: "", want: map[string]int64{}},
		{name: "Edge: comments, blank lines and CRLF", data: "# why\r\n\r\ncontext/auth.md 25000\r\n", want: map[string]int64{"context/auth.md": 25000}},
		{name: "Error: missing size", data: "context/auth.md\n", wantErr: true},
		{name: "Error: extra field", data: "context/auth.md 25000 x\n", wantErr: true},
		{name: "Error: size is not a number", data: "context/auth.md big\n", wantErr: true},
		{name: "Error: size at the limit needs no exception", data: "context/auth.md 20480\n", wantErr: true},
		{name: "Error: document that is not limited", data: "README.md 25000\n", wantErr: true},
		{name: "Error: listed twice", data: "context/auth.md 25000\ncontext/auth.md 26000\n", wantErr: true},
		{name: "Happy path: two exceptions", data: "context/auth.md 25000\nDESIGN.md 30000\n", want: map[string]int64{"context/auth.md": 25000, "DESIGN.md": 30000}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := contextdocs.ParseSizeAllowlist([]byte(tc.data))
			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
