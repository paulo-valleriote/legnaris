package apperr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"legnaris/backend/shared/apperr"
)

func TestSheetImportSchemaUnsupportedIs422(t *testing.T) {
	err := apperr.NewError(apperr.CodeSheetImportSchemaUnsupported, "unsupported", nil)
	assert.Equal(t, 422, err.HttpStatus())
}
