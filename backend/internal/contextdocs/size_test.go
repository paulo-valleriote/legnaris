package contextdocs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/contextdocs"
)

func TestCheckSizes(t *testing.T) {
	limit := contextdocs.DocumentSizeLimit
	adminInfo, err := os.Stat(filepath.Join(repoRoot(t), "context/admin.md"))
	require.NoError(t, err)
	admin := adminInfo.Size()

	tests := []struct {
		name  string
		sizes map[string]int64
		want  []contextdocs.SizeViolation
	}{
		{name: "Edge: no documents", sizes: nil},
		{name: "Edge: an empty document", sizes: map[string]int64{"context/dice.md": 0}},
		{name: "Edge: exactly the limit passes", sizes: map[string]int64{"context/dice.md": limit}},
		{
			name:  "Error: one byte above the limit",
			sizes: map[string]int64{"context/dice.md": limit + 1},
			want:  []contextdocs.SizeViolation{{Path: "context/dice.md", Size: limit + 1, Limit: limit}},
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
		{name: "Happy path: an exception at its recorded size passes", sizes: map[string]int64{"context/admin.md": admin}},
		{
			name:  "Error: an exception that grew",
			sizes: map[string]int64{"context/admin.md": admin + 1},
			want:  []contextdocs.SizeViolation{{Path: "context/admin.md", Size: admin + 1, Limit: admin}},
		},
		{
			name:  "Error: an exception that no longer needs one",
			sizes: map[string]int64{"context/admin.md": limit},
			want:  []contextdocs.SizeViolation{{Path: "context/admin.md", Size: limit, Limit: limit, Stale: true}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := contextdocs.CheckSizes(tc.sizes)
			assert.Equal(t, tc.want, got)
			for _, violation := range got {
				assert.Contains(t, violation.String(), violation.Path)
			}
		})
	}
}
