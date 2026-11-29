package apperr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"legnaris/backend/shared/apperr"
)

func TestPasswordTooLongIs422(t *testing.T) {
	err := apperr.NewError(apperr.CodePasswordTooLong, "password too long", nil).
		WithDetails(map[string]any{"max_bytes": 72})

	assert.Equal(t, 422, err.HttpStatus())
	assert.Equal(t, map[string]any{"max_bytes": 72}, err.Details)
}
