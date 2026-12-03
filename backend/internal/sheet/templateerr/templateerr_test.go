package templateerr_test

import (
	"errors"
	"testing"

	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/internal/sheet/templateerr"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode apperr.Code
		wantMsg  string
	}{
		{
			name:     "Error: malformed slug is a 400",
			err:      template.ErrTemplateIDInvalid,
			wantCode: apperr.CodeInvalidRequest,
			wantMsg:  template.ErrTemplateIDInvalid.Error(),
		},
		{
			name:     "Error: missing id is a 400",
			err:      template.ErrTemplateIDNotProvided,
			wantCode: apperr.CodeInvalidRequest,
			wantMsg:  template.ErrTemplateIDNotProvided.Error(),
		},
		{
			name:     "Error: unknown slug is a 404",
			err:      template.ErrTemplateNotFound,
			wantCode: apperr.CodeNotFound,
			wantMsg:  "template not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapped := templateerr.Map(tt.err)
			var appErr *apperr.Error
			require.ErrorAs(t, mapped, &appErr)
			assert.Equal(t, tt.wantCode, appErr.Code)
			assert.Equal(t, tt.wantMsg, appErr.Message)
		})
	}

	t.Run("nil stays nil", func(t *testing.T) {
		assert.NoError(t, templateerr.Map(nil))
	})

	t.Run("other errors are returned unchanged", func(t *testing.T) {
		other := errors.New("template store is down")
		assert.Same(t, other, templateerr.Map(other))
	})
}
