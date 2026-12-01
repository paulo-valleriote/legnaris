package app

import (
	"legnaris/backend/internal/platform/metrics"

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

func (v versionedRouter) registerWithAliasAfter(prefix string, middleware []echo.MiddlewareFunc, register func(*echo.Group)) {
	register(v.router.Group(APIVersionPrefix+prefix, middleware...))
	aliasMiddleware := append(append([]echo.MiddlewareFunc{}, middleware...), v.aliasMiddleware)
	register(v.router.Group(prefix, aliasMiddleware...))
}

func deprecatedAlias(observer *metrics.Metrics) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Response().Header().Set("Deprecation", "true")
			c.Response().Header().Set("Sunset", APIAliasSunset)
			err := next(c)
			observer.DeprecatedRoute(c.Path())
			return err
		}
	}
}
