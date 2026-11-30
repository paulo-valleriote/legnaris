package app

import (
	"legnaris/backend/internal/platform/metrics"
	"legnaris/backend/shared/logger"

	"github.com/labstack/echo/v5"
)

const (
	APIVersionPrefix = "/v1"
	APIAliasSunset   = "Sun, 28 Feb 2027 00:00:00 GMT"
)

type versionedRouter struct {
	router          *echo.Echo
	aliasMiddleware echo.MiddlewareFunc
}

func newVersionedRouter(router *echo.Echo, aliasMiddleware echo.MiddlewareFunc) versionedRouter {
	return versionedRouter{router: router, aliasMiddleware: aliasMiddleware}
}

func (v versionedRouter) register(prefix string, middleware []echo.MiddlewareFunc, register func(*echo.Group)) {
	register(v.router.Group(APIVersionPrefix+prefix, middleware...))
	aliasMiddleware := append([]echo.MiddlewareFunc{v.aliasMiddleware}, middleware...)
	register(v.router.Group(prefix, aliasMiddleware...))
}

func deprecatedAlias(log logger.StructuredLogger, observer *metrics.Metrics) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Response().Header().Set("Deprecation", "true")
			c.Response().Header().Set("Sunset", APIAliasSunset)
			err := next(c)
			route := c.Path()
			observer.DeprecatedRoute(route)
			log.Warn(c.Request().Context(), "deprecated API alias called",
				logger.Attribute{Key: "method", Value: c.Request().Method},
				logger.Attribute{Key: "route", Value: route},
			)
			return err
		}
	}
}
