package app

import (
	"mime"
	"net/http"
	"net/url"
	"strings"

	"legnaris/backend/shared/apperr"

	"github.com/labstack/echo/v5"
)

const MsgOriginNotAllowed = "origin is not allowed"

func requireAllowedOrigin(origins []string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if !originAllowed(c.Request(), origins) {
				return apperr.NewError(apperr.CodeForbidden, MsgOriginNotAllowed, nil)
			}
			return next(c)
		}
	}
}

const MsgUnsupportedMediaType = "content type must be application/json"

func requireSameSiteJSON(origins []string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			header := c.Request().Header
			if origin := header.Get(echo.HeaderOrigin); origin != "" && !originListed(origin, origins) {
				return apperr.NewError(apperr.CodeForbidden, MsgOriginNotAllowed, nil)
			}
			mediaType, _, err := mime.ParseMediaType(header.Get(echo.HeaderContentType))
			if err != nil || mediaType != echo.MIMEApplicationJSON {
				return apperr.NewError(apperr.CodeUnsupportedMediaType, MsgUnsupportedMediaType, nil)
			}
			return next(c)
		}
	}
}

func originAllowed(r *http.Request, origins []string) bool {
	origin := requestOrigin(r)
	return origin != "" && originListed(origin, origins)
}

func originListed(origin string, origins []string) bool {
	for _, allowed := range origins {
		if strings.EqualFold(origin, allowed) {
			return true
		}
	}
	return false
}

func requestOrigin(r *http.Request) string {
	if origin := r.Header.Get(echo.HeaderOrigin); origin != "" {
		return origin
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		return ""
	}

	parsed, err := url.Parse(referer)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}
