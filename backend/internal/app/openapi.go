package app

import (
	_ "embed"

	"github.com/labstack/echo/v5"
)

//go:embed openapi.yaml
var openAPISpec []byte

func openAPISpecHandler() echo.HandlerFunc {
	return func(c *echo.Context) error {
		return c.Blob(200, "application/yaml", openAPISpec)
	}
}
