package app

import (
	"bytes"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
	sharedjson "legnaris/backend/shared/json"
)

const (
	MsgRateLimited     = "too many attempts; retry later"
	MsgPayloadTooLarge = "request body is too large"
)

const authMaxBody = 16 << 10

type Observer interface {
	RateLimitBlocked()
}

type emailLimiters struct {
	perClient ratelimit.Allower
	global    ratelimit.Allower
}

func rateLimit(ipLimiter ratelimit.Allower, emails emailLimiters, observer Observer) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if allowed, retryAfter := ipLimiter.Allow(ipKey(c), ipLimiter.Now()); !allowed {
				return rateLimited(c, observer, retryAfter)
			}

			if emails.perClient == nil && emails.global == nil {
				return next(c)
			}

			email, err := peekEmail(c)
			if err != nil {
				return err
			}
			if email != "" {
				if allowed, retryAfter := emails.allow(accountKey(email), ipKey(c)); !allowed {
					return rateLimited(c, observer, retryAfter)
				}
			}

			return next(c)
		}
	}
}

func (l emailLimiters) allow(account, client string) (bool, time.Duration) {
	if l.perClient != nil {
		if allowed, retryAfter := l.perClient.Allow(account+"|"+client, l.perClient.Now()); !allowed {
			return false, retryAfter
		}
	}
	if l.global != nil {
		return l.global.Allow(account, l.global.Now())
	}
	return true, 0
}

func rateLimited(c *echo.Context, observer Observer, retryAfter time.Duration) error {
	c.Response().Header().Set(echo.HeaderRetryAfter, strconv.Itoa(retryAfterSeconds(retryAfter)))
	if observer != nil {
		observer.RateLimitBlocked()
	}
	return apperr.NewError(apperr.CodeRateLimited, MsgRateLimited, nil)
}

func retryAfterSeconds(retryAfter time.Duration) int {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		return 1
	}
	return seconds
}

func ipKey(c *echo.Context) string {
	return "ip:" + c.RealIP()
}

func accountKey(email string) string {
	return "account:" + canonicalAccountEmail(email)
}

func canonicalAccountEmail(email string) string {
	canonical, err := user.CanonicalEmail(email)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(email))
	}
	return canonical
}

func peekEmail(c *echo.Context) (string, error) {
	r := c.Request()
	if r.Body == nil {
		return "", nil
	}

	body, err := io.ReadAll(http.MaxBytesReader(c.Response(), r.Body, authMaxBody))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return "", apperr.NewError(apperr.CodePayloadTooLarge, MsgPayloadTooLarge, nil)
	}
	if err != nil {
		return "", nil
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	var payload struct {
		Email string `json:"email"`
	}
	if err := sharedjson.DecodeBytes(body, &payload); err != nil {
		return "", nil
	}
	return strings.TrimSpace(payload.Email), nil
}

func userRateLimit(limiter ratelimit.Allower) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			userID, ok := auth.UserID(c)
			if !ok {
				return next(c)
			}
			if allowed, retryAfter := limiter.Allow("user:"+userID, limiter.Now()); !allowed {
				return rateLimited(c, nil, retryAfter)
			}
			return next(c)
		}
	}
}
