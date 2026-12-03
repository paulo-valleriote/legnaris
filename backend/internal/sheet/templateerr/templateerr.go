package templateerr

import (
	"errors"

	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/apperr"
)

func Map(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, template.ErrTemplateIDNotProvided) || errors.Is(err, template.ErrTemplateIDInvalid) {
		return apperr.NewError(apperr.CodeInvalidRequest, err.Error(), nil)
	}
	if errors.Is(err, template.ErrTemplateNotFound) {
		return apperr.NewError(apperr.CodeNotFound, "template not found", err)
	}
	return err
}
