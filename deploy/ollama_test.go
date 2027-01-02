package deploy_test

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

var exactOllamaBase = regexp.MustCompile(`(?m)^FROM ollama/ollama:\d+\.\d+\.\d+$`)

func TestOllamaServiceIsInternalAndBounded(t *testing.T) {
	doc := readCompose(t)
	ollama, ok := doc.Services["ollama"]
	require.True(t, ok, "production must define an ollama service")
	limits := readLimits(t, composeFile)

	t.Run("Happy path: the embedding runtime has a memory ceiling", func(t *testing.T) {
		assert.Equal(t, "1g", limits.Services["ollama"].MemLimit)
	})

	t.Run("Happy path: the model stays loaded between questions", func(t *testing.T) {
		assert.Equal(t, "-1", ollama.Environment["OLLAMA_KEEP_ALIVE"])
	})

	t.Run("Edge: the runtime publishes no host port and joins only the internal network", func(t *testing.T) {
		assert.Empty(t, ollama.Ports)
		assert.Equal(t, []string{"internal"}, ollama.Networks)
	})

	t.Run("Happy path: the image is built from deploy/ollama", func(t *testing.T) {
		require.NotNil(t, ollama.Build)
		assert.Equal(t, "./ollama", ollama.Build.Context)
	})
}

func TestOllamaURLReachesOnlyTheWorker(t *testing.T) {
	doc := readCompose(t)

	t.Run("Happy path: the worker reaches the runtime by its service name", func(t *testing.T) {
		assert.Equal(t, "http://ollama:11434", doc.Services["worker"].Environment["OLLAMA_URL"])
	})

	t.Run("Edge: no other process names the runtime", func(t *testing.T) {
		for name, svc := range doc.Services {
			if name == "worker" {
				continue
			}
			assert.NotContainsf(t, svc.Environment, "OLLAMA_URL", "%s must not read the embedding runtime", name)
		}
	})
}

func TestStagingHasNoEmbeddingRuntime(t *testing.T) {
	raw, err := os.ReadFile(stagingComposeFile)
	require.NoError(t, err)
	var staging composeDoc
	require.NoError(t, yaml.Unmarshal(raw, &staging))
	limits := readLimits(t, stagingComposeFile)

	t.Run("Happy path: staging declares the runtime only as production-only", func(t *testing.T) {
		assert.Equal(t, []string{"production-only"}, limits.Services["ollama"].Profiles, "staging keeps the text fallback")
	})

	t.Run("Edge: staging's worker overrides OLLAMA_URL to empty", func(t *testing.T) {
		value, present := staging.Services["worker"].Environment["OLLAMA_URL"]
		assert.True(t, present, "without the override the production URL reaches staging")
		assert.Empty(t, value)
	})
}

func TestOllamaImageIsPinnedAndBakesTheModel(t *testing.T) {
	raw, err := os.ReadFile("ollama/Dockerfile")
	require.NoError(t, err)
	text := string(raw)

	t.Run("Happy path: the base is an exact release", func(t *testing.T) {
		assert.Regexp(t, exactOllamaBase, text)
	})

	t.Run("Happy path: the model is pulled at build time into the image", func(t *testing.T) {
		assert.Contains(t, text, "ENV OLLAMA_MODELS=/models")
		assert.Contains(t, text, "RUN legnaris-pull-model embeddinggemma:300m")
	})
}
