package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakePDFJS = `
const item = (str, x, y) => ({ str, width: str.length * 5, transform: [1, 0, 0, 1, x, y] });
const items = [item("right top", 320, 700), item("left top", 60, 700), item("Stage", 60, 650), item("Calm", 200, 650)];
const page = { view: [0, 0, 600, 800], getTextContent: async () => ({ items }) };
export const getDocument = () => ({ promise: Promise.resolve({ numPages: 1, getPage: async () => page }) });
`

func TestExtractText(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	pdfjs := filepath.Join(dir, "pdf.mjs")
	pdf := filepath.Join(dir, "srd.pdf")
	require.NoError(t, os.WriteFile(pdfjs, []byte(fakePDFJS), 0o600))
	require.NoError(t, os.WriteFile(pdf, []byte("pdf"), 0o600))

	for _, test := range []struct {
		name  string
		pages []string
		want  string
	}{
		{"Happy path: a page in the range is read column by column with cells apart", []string{"1-1"}, "left top\nStage Calm\nright top\n"},
		{"Edge: a page outside the range keeps the stored order", []string{"2-3"}, "right topleft top\nStageCalm\n"},
		{"Edge: no range keeps the stored order", nil, "right topleft top\nStageCalm\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out.txt")
			args := append([]string{"../../../scripts/srd/extract-text.mjs", pdf, pdfjs, out}, test.pages...)

			output, err := exec.CommandContext(context.Background(), node, args...).CombinedOutput()
			require.NoError(t, err, string(output))

			text, err := os.ReadFile(out)
			require.NoError(t, err)
			assert.Contains(t, string(text), test.want)
		})
	}
}
