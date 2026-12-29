package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/shared/apperr"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type countingReader struct {
	reader io.Reader
	read   int
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += n
	return n, err
}

func guardedEcho(emails emailLimiters, seen *[]string, middleware ...echo.MiddlewareFunc) *echo.Echo {
	ip := ratelimit.New(1000, time.Minute, nil)
	e := echo.New()
	e.HTTPErrorHandler = HTTPErrorHandler
	e.POST("/", func(c *echo.Context) error {
		body, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		*seen = append(*seen, string(body))
		return c.NoContent(http.StatusOK)
	}, append(middleware, rateLimit(ip, emails, nil))...)
	return e
}

func servePost(t *testing.T, e *echo.Echo, body io.Reader, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", body)
	req.RemoteAddr = remoteAddr
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func paddedBody(size int) string {
	const prefix, suffix = `{"email":"a@example.com","password":"`, `"}`
	return prefix + strings.Repeat("x", size-len(prefix)-len(suffix)) + suffix
}

func TestRateLimit_BodyCap(t *testing.T) {
	limiters := func() emailLimiters {
		return emailLimiters{perClient: ratelimit.New(1, time.Minute, nil)}
	}

	t.Run("Edge: a body of exactly the cap reaches the handler whole", func(t *testing.T) {
		var seen []string
		body := paddedBody(authMaxBody)

		rec := servePost(t, guardedEcho(limiters(), &seen), strings.NewReader(body), "10.0.0.1:1", nil)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, []string{body}, seen)
	})

	t.Run("Error: one byte over the cap is 413 PAYLOAD_TOO_LARGE", func(t *testing.T) {
		var seen []string

		rec := servePost(t, guardedEcho(limiters(), &seen), strings.NewReader(paddedBody(authMaxBody+1)), "10.0.0.1:1", nil)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
		assert.Contains(t, rec.Body.String(), string(apperr.CodePayloadTooLarge))
		assert.Empty(t, seen)
	})

	t.Run("Error: a huge body is refused without being fully read", func(t *testing.T) {
		var seen []string
		body := &countingReader{reader: strings.NewReader(paddedBody(4 << 20))}

		rec := servePost(t, guardedEcho(limiters(), &seen), body, "10.0.0.1:1", nil)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
		assert.LessOrEqual(t, body.read, authMaxBody+1)
	})
}

func TestRateLimit_PerClientAndGlobal(t *testing.T) {
	body := func() io.Reader { return strings.NewReader(loginBody("victim@example.com")) }
	build := func(seen *[]string) *echo.Echo {
		return guardedEcho(emailLimiters{
			perClient: ratelimit.New(2, time.Minute, nil),
			global:    ratelimit.New(3, time.Minute, nil),
		}, seen)
	}

	t.Run("Happy path: attempts from one address do not block the e-mail from another", func(t *testing.T) {
		var seen []string
		e := build(&seen)

		for range 2 {
			require.Equal(t, http.StatusOK, servePost(t, e, body(), "10.0.0.1:1", nil).Code)
		}
		for range 5 {
			assertRateLimited(t, servePost(t, e, body(), "10.0.0.1:1", nil))
		}

		assert.Equal(t, http.StatusOK, servePost(t, e, body(), "10.0.0.2:1", nil).Code)
	})

	t.Run("Edge: the global cap applies across addresses", func(t *testing.T) {
		var seen []string
		e := build(&seen)

		for _, addr := range []string{"10.0.0.1:1", "10.0.0.2:1", "10.0.0.3:1"} {
			require.Equal(t, http.StatusOK, servePost(t, e, body(), addr, nil).Code)
		}

		assertRateLimited(t, servePost(t, e, body(), "10.0.0.4:1", nil))
		assert.Len(t, seen, 3)
	})
}

func TestRequireSameSiteJSON(t *testing.T) {
	const allowed = "https://web.example.com"
	tests := []struct {
		name        string
		origin      string
		contentType string
		want        int
	}{
		{name: "Happy path: allowed origin with JSON", origin: allowed, contentType: "application/json", want: http.StatusOK},
		{name: "Edge: no origin with a charset parameter", contentType: "application/json; charset=utf-8", want: http.StatusOK},
		{name: "Error: foreign origin", origin: "https://evil.example.com", contentType: "application/json", want: http.StatusForbidden},
		{name: "Error: opaque null origin", origin: "null", contentType: "application/json", want: http.StatusForbidden},
		{name: "Error: form content type", origin: allowed, contentType: "text/plain", want: http.StatusUnsupportedMediaType},
		{name: "Error: missing content type", origin: allowed, want: http.StatusUnsupportedMediaType},
		{name: "Error: malformed content type", contentType: "application/json;;=", want: http.StatusUnsupportedMediaType},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var seen []string
			e := guardedEcho(emailLimiters{}, &seen, requireSameSiteJSON([]string{allowed}))
			headers := map[string]string{}
			if tc.origin != "" {
				headers[echo.HeaderOrigin] = tc.origin
			}
			if tc.contentType != "" {
				headers[echo.HeaderContentType] = tc.contentType
			}

			rec := servePost(t, e, strings.NewReader(`{}`), "10.0.0.1:1", headers)

			assert.Equal(t, tc.want, rec.Code, rec.Body.String())
		})
	}
}
