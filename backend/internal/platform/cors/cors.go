package cors

import (
	"net/http"
	"slices"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const stepUpHeader = "X-Step-Up-Token"

const csrfHeader = "X-CSRF-Token"

func Middleware(origins []string) echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     slices.Clone(origins),
		AllowCredentials: true,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPatch,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderContentType,
			echo.HeaderAuthorization,
			echo.HeaderXRequestID,
			"If-None-Match",
			csrfHeader,
			stepUpHeader,
		},
		ExposeHeaders: []string{echo.HeaderXRequestID, "ETag", "Content-Disposition"},
	})
}
