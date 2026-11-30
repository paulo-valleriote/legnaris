package app

import (
	"legnaris/backend/internal/license"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
)

type LicenseController struct{}

func NewLicenseController() *LicenseController {
	return &LicenseController{}
}

func (c *LicenseController) List(ec *echo.Context) error {
	return response.OK(ec, license.Sections())
}
