package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type suiteManifest struct {
	TemplateID string `json:"template_id"`
	Kind       string `json:"kind"`
	Assertion  string `json:"assertion"`
}

func TestEvalSuites(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	suitesDir := filepath.Join(root, "evals", "generation", "suites")
	entries, err := os.ReadDir(suitesDir)
	require.NoError(t, err)

	suites := make(map[string]suiteManifest, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(suitesDir, entry.Name())
		manifest := readSuiteManifest(t, dir)
		assert.Equal(t, entry.Name(), manifest.TemplateID)
		suites[entry.Name()] = manifest
	}

	templates := template.DefaultTemplates()
	known := make(map[string]template.Template, len(templates))
	for _, tmpl := range templates {
		known[tmpl.ID] = tmpl
		if tmpl.State != template.StateActive || !templateHasGeneratableFields(tmpl) {
			continue
		}
		manifest, ok := suites[tmpl.ID]
		if !ok {
			t.Errorf("template %q has generatable fields but no eval suite", tmpl.ID)
			continue
		}
		assert.Truef(t, tmpl.AcceptsKind(plan.SheetKind(manifest.Kind)), "template %q does not accept kind %q", tmpl.ID, manifest.Kind)
		dataset := readDataset(t, filepath.Join(suitesDir, tmpl.ID, "dataset.json"))
		assert.NotEmptyf(t, dataset, "template %q has an empty eval dataset", tmpl.ID)
		assert.FileExistsf(t, filepath.Join(suitesDir, tmpl.ID, manifest.Assertion), "template %q assertion is missing", tmpl.ID)
	}

	for id := range suites {
		if _, ok := known[id]; !ok {
			t.Errorf("eval suite %q has no template", id)
		}
	}

	character := readDataset(t, filepath.Join(suitesDir, "fifth_character_v1", "dataset.json"))
	assert.Len(t, character, 60)
	statBlock := readDataset(t, filepath.Join(suitesDir, "fifth_stat_block_v1", "dataset.json"))
	assert.Len(t, statBlock, 12)
	for _, testCase := range statBlock {
		metadata, ok := testCase["metadata"].(map[string]any)
		require.True(t, ok)
		expected, ok := metadata["expected"].(map[string]any)
		require.True(t, ok)
		_, exact := expected["challengeRating"]
		_, min := expected["challengeRatingMin"]
		_, max := expected["challengeRatingMax"]
		assert.True(t, exact || (min && max), "case %v needs a challenge rating expectation", testCase["description"])
	}
}

func readSuiteManifest(t *testing.T, dir string) suiteManifest {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "suite.json"))
	require.NoError(t, err)
	var manifest suiteManifest
	require.NoError(t, json.Unmarshal(raw, &manifest))
	require.NotEmpty(t, manifest.TemplateID)
	require.NotEmpty(t, manifest.Kind)
	require.NotEmpty(t, manifest.Assertion)
	return manifest
}

func readDataset(t *testing.T, path string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var cases []map[string]any
	require.NoError(t, json.Unmarshal(raw, &cases))
	return cases
}

func templateHasGeneratableFields(tmpl template.Template) bool {
	for _, kind := range tmpl.Kinds {
		if groupHasGeneratableFields(tmpl.Fields, kind) {
			return true
		}
	}
	return false
}

func groupHasGeneratableFields(group template.FieldGroup, kind plan.SheetKind) bool {
	for _, node := range group {
		if node.Schema != nil && node.Schema.GeneratableFor(kind) {
			return true
		}
		if groupHasGeneratableFields(node.Children, kind) {
			return true
		}
		if node.List != nil && groupHasGeneratableFields(node.List.Shape, kind) {
			return true
		}
	}
	return false
}
