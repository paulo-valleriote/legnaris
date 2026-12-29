package app_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRouterPublicAuthGuards(t *testing.T) {
	h, _ := newWiringRouterWithEnv(t, nil)
	oversized := `{"email":"a@example.com","password":"` + strings.Repeat("x", 16<<10) + `"}`

	tests := []struct {
		name        string
		path        string
		body        string
		origin      string
		contentType string
		want        int
	}{
		{name: "Error: login refuses an oversized body", path: "/auth/login", body: oversized, contentType: "application/json", want: http.StatusRequestEntityTooLarge},
		{name: "Error: register refuses an oversized body", path: "/auth/register", body: oversized, contentType: "application/json", want: http.StatusRequestEntityTooLarge},
		{name: "Error: forgot-password refuses an oversized body", path: "/auth/password/forgot", body: oversized, contentType: "application/json", want: http.StatusRequestEntityTooLarge},
		{name: "Error: login refuses a foreign origin", path: "/auth/login", body: `{}`, origin: "https://evil.example.com", contentType: "application/json", want: http.StatusForbidden},
		{name: "Error: register refuses a foreign origin", path: "/v1/auth/register", body: `{}`, origin: "https://evil.example.com", contentType: "application/json", want: http.StatusForbidden},
		{name: "Error: login refuses a form content type", path: "/auth/login", body: `{}`, contentType: "text/plain", want: http.StatusUnsupportedMediaType},
		{name: "Error: register refuses a form content type", path: "/auth/register", body: `{}`, contentType: "application/x-www-form-urlencoded", want: http.StatusUnsupportedMediaType},
		{name: "Error: challenge verify refuses a foreign origin", path: "/auth/challenge/verify", body: `{}`, origin: "https://evil.example.com", contentType: "application/json", want: http.StatusForbidden},
		{name: "Error: challenge verify refuses a form content type", path: "/auth/challenge/verify", body: `{}`, contentType: "text/plain", want: http.StatusUnsupportedMediaType},
		{name: "Error: password reset refuses a foreign origin", path: "/auth/password/reset", body: `{}`, origin: "https://evil.example.com", contentType: "application/json", want: http.StatusForbidden},
		{name: "Error: password reset refuses a form content type", path: "/auth/password/reset", body: `{}`, contentType: "text/plain", want: http.StatusUnsupportedMediaType},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.RemoteAddr = "198.51.100.9:4000"
			req.Header.Set("Content-Type", tc.contentType)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			assert.Equal(t, tc.want, rec.Code, rec.Body.String())
		})
	}
}

type wiringCountingReader struct {
	reader io.Reader
	read   int
}

func (r *wiringCountingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += n
	return n, err
}

func TestRouterPublicAuthBodiesAreNotFullyRead(t *testing.T) {
	h, _ := newWiringRouterWithEnv(t, nil)

	tests := []struct {
		name string
		path string
	}{
		{name: "Error: login stops reading at the cap", path: "/auth/login"},
		{name: "Error: register stops reading at the cap", path: "/auth/register"},
		{name: "Error: forgot-password stops reading at the cap", path: "/auth/password/forgot"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := &wiringCountingReader{reader: strings.NewReader(strings.Repeat("x", 4<<20))}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, body)
			req.RemoteAddr = "198.51.100.10:4000"
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
			assert.LessOrEqual(t, body.read, 16<<10+1)
		})
	}
}
