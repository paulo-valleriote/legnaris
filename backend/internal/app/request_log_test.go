package app_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"legnaris/backend/shared/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLogHoldsNoURL(t *testing.T) {
	cases := []struct {
		name      string
		method    string
		target    string
		secret    string
		wantRoute string
	}{
		{name: "Happy path: an invite preview logs the route pattern", method: http.MethodGet, target: "/v1/campaigns/invite/s3cretcode", secret: "s3cretcode", wantRoute: "/v1/campaigns/invite/:code"},
		{name: "Happy path: the admin search logs no query", method: http.MethodGet, target: "/v1/admin/users?email=someone%40example.com", secret: "someone", wantRoute: "/v1/admin/users"},
		{name: "Edge: the password preview logs the route pattern", method: http.MethodPost, target: "/v1/campaigns/invite/s3cretcode/preview", secret: "s3cretcode", wantRoute: "/v1/campaigns/invite/:code/preview"},
		{name: "Edge: the deprecated alias logs the route pattern", method: http.MethodGet, target: "/campaigns/invite/s3cretcode", secret: "s3cretcode", wantRoute: "/campaigns/invite/:code"},
		{name: "Error: an unknown path is not echoed", method: http.MethodGet, target: "/join/s3cretcode?email=someone%40example.com", secret: "s3cretcode"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router, _ := newWiringEcho(t, nil)
			var out bytes.Buffer
			router.Logger = slog.New(slog.NewJSONHandler(&out, nil))

			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), tc.method, tc.target, http.NoBody))

			assert.NotContains(t, out.String(), tc.secret)
			var entry struct {
				Msg    string `json:"msg"`
				Route  string `json:"route"`
				Status int    `json:"status"`
			}
			require.NoError(t, json.DecodeBytes(bytes.TrimSpace(out.Bytes()), &entry))
			assert.Contains(t, []string{"REQUEST", "REQUEST_ERROR"}, entry.Msg)
			assert.Equal(t, tc.wantRoute, entry.Route)
			assert.NotZero(t, entry.Status)
		})
	}
}
