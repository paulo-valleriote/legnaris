package auth

import (
	"context"
	"errors"
	"strings"

	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/requestcache"

	"github.com/labstack/echo/v5"
)

const MsgAdminNotFound = "not found"

type StepUpConsumer interface {
	ConsumeStepUp(ctx context.Context, userID, action, token string) error
}

func AdminGate(tokens TokenManager, allowlist []string, active ActiveAccountChecker) echo.MiddlewareFunc {
	allowed := make(map[string]struct{}, len(allowlist))
	for _, id := range allowlist {
		allowed[id] = struct{}{}
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			raw, ok := bearerToken(c.Request().Header.Get("Authorization"))
			if !ok {
				return adminNotFound()
			}
			userID, err := tokens.Parse(raw)
			if err != nil {
				return adminNotFound()
			}
			if _, ok := allowed[userID]; !ok {
				return adminNotFound()
			}
			c.SetRequest(c.Request().WithContext(requestcache.WithScope(c.Request().Context())))
			if active != nil {
				if err := active.EnsureActive(c.Request().Context(), userID); err != nil {
					var appErr *apperr.Error
					if errors.As(err, &appErr) && appErr.Code == apperr.CodeInternal {
						return err
					}
					return adminNotFound()
				}
			}
			c.Set(UserIDContextKey, userID)
			return next(c)
		}
	}
}

func RequireStepUp(consumer StepUpConsumer, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			userID, _ := UserID(c)
			token := strings.TrimSpace(c.Request().Header.Get(StepUpHeader))
			if err := consumer.ConsumeStepUp(c.Request().Context(), userID, action, token); err != nil {
				return err
			}
			return next(c)
		}
	}
}

func adminNotFound() error {
	return apperr.NewError(apperr.CodeNotFound, MsgAdminNotFound, nil)
}
