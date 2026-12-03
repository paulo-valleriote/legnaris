package generation_test

import (
	"context"
	"errors"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreate_TemplateLookupErrors(t *testing.T) {
	tests := []struct {
		name        string
		templateID  string
		lookupErr   error
		wantCode    apperr.Code
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "Error: a malformed template slug is a 400",
			templateID:  "Not A Slug",
			lookupErr:   template.ErrTemplateIDInvalid,
			wantCode:    apperr.CodeInvalidRequest,
			wantStatus:  400,
			wantMessage: template.ErrTemplateIDInvalid.Error(),
		},
		{
			name:        "Error: an unknown template slug is a 404",
			templateID:  "missing_v1",
			lookupErr:   template.ErrTemplateNotFound,
			wantCode:    apperr.CodeNotFound,
			wantStatus:  404,
			wantMessage: "template not found",
		},
		{
			name:        "Error: an internal template lookup failure stays a 500",
			templateID:  "fantasy_v1",
			lookupErr:   errors.New("template store is down"),
			wantCode:    apperr.CodeInternal,
			wantStatus:  500,
			wantMessage: generation.MsgUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, defaultCfg())
			f.templates.EXPECT().FetchTemplate(mock.Anything, mock.Anything).Return(nil, tt.lookupErr).Once()

			_, err := f.svc.Create(context.Background(), generation.CreateCommand{
				UserID:     userID,
				TemplateID: tt.templateID,
				Kind:       "character",
				Concept:    validText,
			})

			requireCode(t, err, tt.wantCode, tt.wantStatus)
			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, tt.wantMessage, appErr.Message)
		})
	}
}
