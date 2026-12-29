package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/auth"
	"legnaris/backend/shared/apperr"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	adminTestAdminID  = "01900000-0000-7000-8000-00000000a101"
	adminTestOtherID  = "01900000-0000-7000-8000-00000000a102"
	adminTestTargetID = "01900000-0000-7000-8000-00000000a103"
)

type adminTestActive struct {
	err error
}

func (a adminTestActive) EnsureActive(context.Context, string) error {
	return a.err
}

type adminTestStepUp struct {
	valid    string
	consumed int
}

func (s *adminTestStepUp) ConsumeStepUp(_ context.Context, _, _, token string) error {
	switch {
	case strings.TrimSpace(token) == "":
		return apperr.NewError(apperr.CodeStepUpRequired, auth.MsgStepUpRequired, nil)
	case token != s.valid:
		return apperr.NewError(apperr.CodeStepUpInvalid, auth.MsgStepUpInvalid, nil)
	}
	s.consumed++
	return nil
}

type adminTestService struct {
	view           admin.View
	viewByIDCmd    admin.ViewByIDCommand
	viewByEmailCmd admin.ViewByEmailCommand
	viewErr        error
	resetResult    admin.ResetQuotaResult
	resetErr       error
	resetCmd       admin.ResetQuotaCommand
	grantResult    admin.GrantCompResult
	grantErr       error
	grantCmd       admin.GrantCompCommand
	revokeResult   admin.RevokeCompResult
	revokeErr      error
	revokeCmd      admin.RevokeCompCommand
	refundResult   admin.RefundResult
	refundErr      error
	refundCmd      admin.RefundCommand
}

func (s *adminTestService) ViewByID(_ context.Context, command admin.ViewByIDCommand) (admin.View, error) {
	s.viewByIDCmd = command
	return s.view, s.viewErr
}

func (s *adminTestService) ViewByEmail(_ context.Context, command admin.ViewByEmailCommand) (admin.View, error) {
	s.viewByEmailCmd = command
	return s.view, s.viewErr
}

func (s *adminTestService) ResetQuota(_ context.Context, command admin.ResetQuotaCommand) (admin.ResetQuotaResult, error) {
	s.resetCmd = command
	return s.resetResult, s.resetErr
}

func (s *adminTestService) PrecheckResetQuota(context.Context, admin.ResetQuotaCommand) error {
	return s.resetErr
}

func (s *adminTestService) PrecheckGrantComp(context.Context, admin.GrantCompCommand) error {
	return s.grantErr
}

func (s *adminTestService) PrecheckRevokeComp(context.Context, admin.RevokeCompCommand) error {
	return s.revokeErr
}

func (s *adminTestService) PrecheckRefund(context.Context, admin.RefundCommand) error {
	return s.refundErr
}

func (s *adminTestService) GrantComp(_ context.Context, command admin.GrantCompCommand) (admin.GrantCompResult, error) {
	s.grantCmd = command
	return s.grantResult, s.grantErr
}

func (s *adminTestService) RevokeComp(_ context.Context, command admin.RevokeCompCommand) (admin.RevokeCompResult, error) {
	s.revokeCmd = command
	return s.revokeResult, s.revokeErr
}

func (s *adminTestService) Refund(_ context.Context, command admin.RefundCommand) (admin.RefundResult, error) {
	s.refundCmd = command
	return s.refundResult, s.refundErr
}

func newAdminTestRouter(t *testing.T, service AdminService, active adminTestActive) (*echo.Echo, auth.TokenManager, *adminTestStepUp) {
	t.Helper()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	tokens, err := auth.NewTokenManager("admin-test-secret", time.Hour, auth.Clock(func() time.Time { return now }))
	require.NoError(t, err)
	stepUp := &adminTestStepUp{valid: "good-token"}

	router := echo.New()
	router.HTTPErrorHandler = HTTPErrorHandler
	router.Use(middleware.RequestID())
	controller := NewAdminController(service).WithStepUp(stepUp)
	group := router.Group("/admin", auth.AdminGate(tokens, []string{adminTestAdminID}, active))
	group.GET("/users/:id", controller.ViewByID)
	group.GET("/users", controller.ViewByEmail)
	group.POST("/users/:id/quota/reset", controller.ResetQuota)
	group.POST("/users/:id/comp", controller.GrantComp)
	group.POST("/users/:id/comp/revoke", controller.RevokeComp)
	group.POST("/users/:id/refund", controller.Refund)
	group.Any("/*", controller.NotFound)
	return router, tokens, stepUp
}

func adminToken(t *testing.T, tokens auth.TokenManager, userID string) string {
	t.Helper()
	issued, err := tokens.Issue(userID)
	require.NoError(t, err)
	return issued.Value
}

func doAdminRequest(t *testing.T, router *echo.Echo, method, path, token, stepUp, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	request.RemoteAddr = "203.0.113.9:1234"
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if stepUp != "" {
		request.Header.Set(auth.StepUpHeader, stepUp)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func errorCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	return body.Error.Code
}

func TestAdminRoutes_Gate(t *testing.T) {
	service := &adminTestService{view: admin.View{User: admin.UserView{ID: adminTestTargetID}}}
	router, tokens, _ := newAdminTestRouter(t, service, adminTestActive{})
	admin := adminToken(t, tokens, adminTestAdminID)
	other := adminToken(t, tokens, adminTestOtherID)

	tests := []struct {
		name   string
		method string
		path   string
		token  string
		status int
	}{
		{name: "Error: a missing token is a not found", method: http.MethodGet, path: "/admin/users/" + adminTestTargetID, status: http.StatusNotFound},
		{name: "Error: an invalid token is a not found", method: http.MethodGet, path: "/admin/users/" + adminTestTargetID, token: "bad", status: http.StatusNotFound},
		{name: "Error: a non-admin token is a not found", method: http.MethodGet, path: "/admin/users/" + adminTestTargetID, token: other, status: http.StatusNotFound},
		{name: "Error: an unknown admin path is a not found", method: http.MethodGet, path: "/admin/unknown", token: admin, status: http.StatusNotFound},
		{name: "Error: a wrong method is a not found", method: http.MethodGet, path: "/admin/users/" + adminTestTargetID + "/quota/reset", token: admin, status: http.StatusNotFound},
		{name: "Error: OPTIONS is a not found", method: http.MethodOptions, path: "/admin/users/" + adminTestTargetID, token: admin, status: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := doAdminRequest(t, router, tc.method, tc.path, tc.token, "", "")
			assert.Equal(t, tc.status, recorder.Code)
			if tc.status == http.StatusNotFound {
				assert.Equal(t, string(apperr.CodeNotFound), errorCode(t, recorder))
			}
		})
	}

	t.Run("Error: a deleting admin is a not found", func(t *testing.T) {
		deletingRouter, deletingTokens, _ := newAdminTestRouter(t, service, adminTestActive{err: apperr.NewError(apperr.CodeForbidden, "deleting", nil)})
		recorder := doAdminRequest(t, deletingRouter, http.MethodGet, "/admin/users/"+adminTestTargetID, adminToken(t, deletingTokens, adminTestAdminID), "", "")
		assert.Equal(t, http.StatusNotFound, recorder.Code)
		assert.Equal(t, string(apperr.CodeNotFound), errorCode(t, recorder))
	})

	t.Run("Error: an active-lookup store failure stays a 500", func(t *testing.T) {
		failingRouter, failingTokens, _ := newAdminTestRouter(t, service, adminTestActive{err: apperr.NewError(apperr.CodeInternal, "store down", nil)})
		recorder := doAdminRequest(t, failingRouter, http.MethodGet, "/admin/users/"+adminTestTargetID, adminToken(t, failingTokens, adminTestAdminID), "", "")
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestAdminRoutes_Reads(t *testing.T) {
	view := admin.View{User: admin.UserView{ID: adminTestTargetID, Email: "target@example.com"}, Plan: "paid"}
	service := &adminTestService{view: view}
	router, tokens, _ := newAdminTestRouter(t, service, adminTestActive{})
	admin := adminToken(t, tokens, adminTestAdminID)

	t.Run("Happy path: a by-id read returns the view", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodGet, "/admin/users/"+adminTestTargetID, admin, "", "")
		require.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), adminTestTargetID)
	})

	t.Run("Happy path: a by-email read returns the view", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodGet, "/admin/users?email=target@example.com", admin, "", "")
		require.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "target@example.com")
	})

	t.Run("Error: a store failure stays a 500", func(t *testing.T) {
		failing := &adminTestService{viewErr: apperr.NewError(apperr.CodeInternal, "admin operation failed", nil)}
		failingRouter, failingTokens, _ := newAdminTestRouter(t, failing, adminTestActive{})
		recorder := doAdminRequest(t, failingRouter, http.MethodGet, "/admin/users/"+adminTestTargetID, adminToken(t, failingTokens, adminTestAdminID), "", "")
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestAdminRoutes_ResetQuota(t *testing.T) {
	service := &adminTestService{resetResult: admin.ResetQuotaResult{Status: "reset"}}
	router, tokens, _ := newAdminTestRouter(t, service, adminTestActive{})
	admin := adminToken(t, tokens, adminTestAdminID)
	path := "/admin/users/" + adminTestTargetID + "/quota/reset"

	t.Run("Error: a write without a step-up is forbidden with STEP_UP_REQUIRED", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "", `{"reason":"support"}`)
		assert.Equal(t, http.StatusForbidden, recorder.Code)
		assert.Equal(t, string(apperr.CodeStepUpRequired), errorCode(t, recorder))
	})

	t.Run("Error: an invalid step-up is forbidden with STEP_UP_INVALID", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "wrong", `{"reason":"support"}`)
		assert.Equal(t, http.StatusForbidden, recorder.Code)
		assert.Equal(t, string(apperr.CodeStepUpInvalid), errorCode(t, recorder))
	})

	t.Run("Error: a malformed body is INVALID_JSON", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "good-token", `{"reason":`)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Equal(t, string(apperr.CodeInvalidJSON), errorCode(t, recorder))
	})

	t.Run("Error: an unknown body field is INVALID_JSON", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "good-token", `{"reason":"x","extra":1}`)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Equal(t, string(apperr.CodeInvalidJSON), errorCode(t, recorder))
	})

	t.Run("Happy path: a valid write reaches the service and answers reset", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "good-token", `{"reason":" support "}`)
		require.Equal(t, http.StatusOK, recorder.Code)
		assert.JSONEq(t, `{"data":{"status":"reset"}}`, recorder.Body.String())
		assert.Equal(t, adminTestAdminID, service.resetCmd.ActorUserID)
		assert.Equal(t, adminTestTargetID, service.resetCmd.TargetUserID)
		assert.Equal(t, " support ", service.resetCmd.Reason)
		assert.NotEmpty(t, service.resetCmd.RequestID)
		assert.NotEmpty(t, service.resetCmd.ClientIP)
	})
}

func TestAdminRoutes_Comp(t *testing.T) {
	service := &adminTestService{
		grantResult:  admin.GrantCompResult{Status: "granted", Subscription: &admin.CompView{ID: "comp-1", PlanID: "paid", Provider: "comp", Status: "active"}},
		revokeResult: admin.RevokeCompResult{Status: "canceled"},
	}
	router, tokens, _ := newAdminTestRouter(t, service, adminTestActive{})
	admin := adminToken(t, tokens, adminTestAdminID)

	t.Run("Error: comp writes require the admin step-up", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, "/admin/users/"+adminTestTargetID+"/comp", admin, "", `{"planId":"paid","expiresAt":"2027-01-01T00:00:00Z","reason":"x"}`)
		assert.Equal(t, http.StatusForbidden, recorder.Code)
		assert.Equal(t, string(apperr.CodeStepUpRequired), errorCode(t, recorder))
	})

	t.Run("Happy path: a grant returns 201 with the subscription view", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, "/admin/users/"+adminTestTargetID+"/comp", admin, "good-token", `{"planId":"paid","expiresAt":"2027-01-01T00:00:00Z","reason":"support"}`)
		require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
		assert.Contains(t, recorder.Body.String(), "comp-1")
		assert.Equal(t, adminTestAdminID, service.grantCmd.ActorUserID)
		assert.Equal(t, "paid", service.grantCmd.PlanID)
		assert.Equal(t, "support", service.grantCmd.Reason)
	})

	t.Run("Happy path: a revoke returns 200 canceled", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, "/admin/users/"+adminTestTargetID+"/comp/revoke", admin, "good-token", `{"reason":"abuse"}`)
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		assert.JSONEq(t, `{"data":{"status":"canceled"}}`, recorder.Body.String())
		assert.Equal(t, "abuse", service.revokeCmd.Reason)
	})
}

func TestAdminWrites_StepUpConsumption(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		setError   func(*adminTestService, error)
		setSuccess func(*adminTestService)
		wantStatus int
	}{
		{
			name: "Happy path: quota reset consumes once",
			path: "/admin/users/" + adminTestTargetID + "/quota/reset",
			body: `{"reason":"support"}`,
			setError: func(service *adminTestService, err error) {
				service.resetErr = err
			},
			setSuccess: func(service *adminTestService) {
				service.resetResult = admin.ResetQuotaResult{Status: "reset"}
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "Happy path: comp grant consumes once",
			path: "/admin/users/" + adminTestTargetID + "/comp",
			body: `{"planId":"paid","expiresAt":"2027-01-01T00:00:00Z","reason":"support"}`,
			setError: func(service *adminTestService, err error) {
				service.grantErr = err
			},
			setSuccess: func(service *adminTestService) {
				service.grantResult = admin.GrantCompResult{Status: "granted"}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "Happy path: comp revoke consumes once",
			path: "/admin/users/" + adminTestTargetID + "/comp/revoke",
			body: `{"reason":"abuse"}`,
			setError: func(service *adminTestService, err error) {
				service.revokeErr = err
			},
			setSuccess: func(service *adminTestService) {
				service.revokeResult = admin.RevokeCompResult{Status: "canceled"}
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "Happy path: refund consumes once",
			path: "/admin/users/" + adminTestTargetID + "/refund",
			body: `{"override":false,"reason":"goodwill"}`,
			setError: func(service *adminTestService, err error) {
				service.refundErr = err
			},
			setSuccess: func(service *adminTestService) {
				service.refundResult = admin.RefundResult{Status: "requested"}
			},
			wantStatus: http.StatusAccepted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &adminTestService{}
			tt.setSuccess(service)
			router, tokens, stepUp := newAdminTestRouter(t, service, adminTestActive{})
			admin := adminToken(t, tokens, adminTestAdminID)

			malformed := doAdminRequest(t, router, http.MethodPost, tt.path, admin, "", `{"reason":`)
			assert.Equal(t, http.StatusBadRequest, malformed.Code)
			assert.Zero(t, stepUp.consumed)

			tt.setError(service, apperr.NewError(apperr.CodeNotFound, "user not found", nil))
			missing := doAdminRequest(t, router, http.MethodPost, tt.path, admin, "good-token", tt.body)
			assert.Equal(t, http.StatusNotFound, missing.Code)
			assert.Zero(t, stepUp.consumed)

			tt.setError(service, apperr.NewError(apperr.CodeConflict, "deterministic conflict", nil))
			conflict := doAdminRequest(t, router, http.MethodPost, tt.path, admin, "good-token", tt.body)
			assert.Equal(t, http.StatusConflict, conflict.Code)
			assert.Zero(t, stepUp.consumed)

			tt.setError(service, nil)
			forbidden := doAdminRequest(t, router, http.MethodPost, tt.path, admin, "", tt.body)
			assert.Equal(t, http.StatusForbidden, forbidden.Code)
			assert.Zero(t, stepUp.consumed)

			success := doAdminRequest(t, router, http.MethodPost, tt.path, admin, "good-token", tt.body)
			assert.Equal(t, tt.wantStatus, success.Code)
			assert.Equal(t, 1, stepUp.consumed)
		})
	}
}

func TestAdminRoutes_Refund(t *testing.T) {
	service := &adminTestService{refundResult: admin.RefundResult{Status: "requested"}}
	router, tokens, _ := newAdminTestRouter(t, service, adminTestActive{})
	admin := adminToken(t, tokens, adminTestAdminID)
	path := "/admin/users/" + adminTestTargetID + "/refund"

	t.Run("Error: a refund requires the admin step-up", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "", `{"override":false,"reason":"x"}`)
		assert.Equal(t, http.StatusForbidden, recorder.Code)
		assert.Equal(t, string(apperr.CodeStepUpRequired), errorCode(t, recorder))
	})

	t.Run("Happy path: a refund answers 202 requested with the override and reason", func(t *testing.T) {
		recorder := doAdminRequest(t, router, http.MethodPost, path, admin, "good-token", `{"override":true,"reason":"goodwill"}`)
		require.Equal(t, http.StatusAccepted, recorder.Code, recorder.Body.String())
		assert.JSONEq(t, `{"data":{"status":"requested"}}`, recorder.Body.String())
		assert.True(t, service.refundCmd.Override)
		assert.Equal(t, "goodwill", service.refundCmd.Reason)
	})
}

func TestAdminReadsCarryTheAuditContext(t *testing.T) {
	cases := []struct {
		name string
		path string
		got  func(*adminTestService) []string
		want string
	}{
		{
			name: "Happy path: the read by id names the actor and the target",
			path: "/admin/users/" + adminTestTargetID,
			got: func(s *adminTestService) []string {
				return []string{s.viewByIDCmd.ActorUserID, s.viewByIDCmd.TargetUserID, s.viewByIDCmd.RequestID, s.viewByIDCmd.ClientIP}
			},
			want: adminTestTargetID,
		},
		{
			name: "Happy path: the read by e-mail names the actor and the address",
			path: "/admin/users?email=target%40example.com",
			got: func(s *adminTestService) []string {
				return []string{s.viewByEmailCmd.ActorUserID, s.viewByEmailCmd.Email, s.viewByEmailCmd.RequestID, s.viewByEmailCmd.ClientIP}
			},
			want: "target@example.com",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := &adminTestService{}
			router, tokens, _ := newAdminTestRouter(t, service, adminTestActive{})
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, http.NoBody)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+adminToken(t, tokens, adminTestAdminID))
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			require.Equal(t, http.StatusOK, recorder.Code)
			requestID := recorder.Header().Get(echo.HeaderXRequestID)
			require.NotEmpty(t, requestID)
			assert.Equal(t, []string{adminTestAdminID, tc.want, requestID, "192.0.2.1"}, tc.got(service))
		})
	}
}
