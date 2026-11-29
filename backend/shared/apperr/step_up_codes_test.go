package apperr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"legnaris/backend/shared/apperr"
)

func TestStepUpCodesAreForbidden(t *testing.T) {
	for _, code := range []apperr.Code{apperr.CodeStepUpRequired, apperr.CodeStepUpInvalid} {
		err := apperr.NewError(code, "step-up", nil)
		assert.Equal(t, 403, err.HttpStatus())
	}
}
