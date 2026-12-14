package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestFailFieldsKeepsRecordedMetadataWhenEmpty(t *testing.T) {
	values := func(doc bson.D) map[string]any {
		out := make(map[string]any, len(doc))
		for _, element := range doc {
			out[element.Key] = element.Value
		}
		return out
	}

	t.Run("Happy path: a settled job records its status, prompt version, catalog version and model", func(t *testing.T) {
		fields := values(failFields(ErrorCodeProviderFailed, Metadata{PromptVersion: "v1+abc", CatalogVersion: "cat", Model: "model"}))

		assert.Equal(t, StatusFailed, fields[fieldStatus])
		assert.Equal(t, ErrorCodeProviderFailed, fields[fieldErrorCode])
		assert.Equal(t, "v1+abc", fields[fieldPromptVersion])
		assert.Equal(t, "cat", fields[fieldCatalogVersion])
		assert.Equal(t, "model", fields[fieldModel])
	})

	t.Run("Edge: an expired job without metadata keeps the prompt version it recorded", func(t *testing.T) {
		fields := values(failFields(ErrorCodeLeaseExpired, Metadata{}))

		assert.Equal(t, StatusFailed, fields[fieldStatus])
		assert.NotContains(t, fields, fieldPromptVersion)
		assert.NotContains(t, fields, fieldCatalogVersion)
		assert.NotContains(t, fields, fieldModel)
	})
}
