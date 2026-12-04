package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"legnaris/backend/shared/apperr"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminOptionsMask(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		mask   bool
	}{
		{name: "Happy path: a normal admin GET passes", method: http.MethodGet, path: "/admin/users"},
		{name: "Happy path: a normal admin OPTIONS on a non-admin path passes", method: http.MethodOptions, path: "/public"},
		{name: "Edge: OPTIONS on /admin is masked", method: http.MethodOptions, path: "/admin", mask: true},
		{name: "Edge: OPTIONS on /admin/ is masked", method: http.MethodOptions, path: "/admin/", mask: true},
		{name: "Edge: OPTIONS on an admin path is masked", method: http.MethodOptions, path: "/admin/users", mask: true},
		{name: "Edge: OPTIONS on /v1/admin is masked", method: http.MethodOptions, path: "/v1/admin", mask: true},
		{name: "Edge: OPTIONS on a versioned admin path is masked", method: http.MethodOptions, path: "/v1/admin/users/1", mask: true},
		{name: "Edge: a GET on an admin path is not masked by the OPTIONS rule", method: http.MethodGet, path: "/admin/users/1"},
		{name: "Edge: OPTIONS on /adminx is not masked", method: http.MethodOptions, path: "/adminx"},
		{name: "Edge: OPTIONS on /v1/adminx is not masked", method: http.MethodOptions, path: "/v1/adminx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := func(*echo.Context) error {
				called = true
				return nil
			}
			router := echo.New()
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			context := router.NewContext(request, httptest.NewRecorder())

			err := adminOptionsMask(next)(context)
			if tt.mask {
				require.Error(t, err)
				var appErr *apperr.Error
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperr.CodeNotFound, appErr.Code)
				assert.False(t, called)
				return
			}
			require.NoError(t, err)
			assert.True(t, called)
		})
	}
}
