package apperr_test

import (
	"testing"

	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/assert"
)

func TestConnectionLimit(t *testing.T) {
	t.Run("Happy path: the realtime connection limit is a 429", func(t *testing.T) {
		err := apperr.NewError(apperr.CodeConnectionLimit, "too many realtime connections", nil)
		assert.Equal(t, 429, err.HttpStatus())
		assert.Equal(t, apperr.CodeConnectionLimit, err.Code)
	})
}
