package app

import (
	"net/http"
	"strconv"
	"strings"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/platform/cors"
	"legnaris/backend/internal/platform/health"
	"legnaris/backend/internal/platform/metrics"
	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func NewRouter(deps env.Env, modules *Modules, httpMetrics *metrics.Metrics) *echo.Echo {
	router := echo.New()
	router.HTTPErrorHandler = HTTPErrorHandler
	router.IPExtractor = modules.ClientIP

	router.Use(middleware.RequestID())
	router.Use(cors.Middleware(deps.Variables.CORSOrigins))
	router.Use(adminOptionsMask)
	router.Use(httpMetrics.Middleware)
	router.Use(requestLogger())
	router.Use(middleware.Recover())

	httpMetrics.Register(router)

	versions := newVersionedRouter(router, deprecatedAlias(httpMetrics))

	funnelController := NewFunnelController(httpMetrics)
	versions.register("/funnel", nil, func(group *echo.Group) {
		group.POST("/home", funnelController.Home, funnelRateLimit(modules.PublicLimiter))
	})

	probes := router.Group("")
	health.RegisterHealthRoutes(probes)
	health.RegisterReadyRoute(probes, modules.Readiness, deps.Variables.DatabasePingTimeout)
	versions.register("/auth", nil, func(group *echo.Group) {
		registerAuthRoutes(group, modules, deps.Variables.CORSOrigins, httpMetrics)
	})

	registerCSPReportRoute(router, deps, modules.PublicLimiter, httpMetrics)

	requireAuth := auth.Middleware(modules.Auth.TokenManager)
	requireActive := auth.RejectDeleting(modules.activeAccounts())
	limitUser := userRateLimit(modules.UserLimiter)

	versions.register("/templates", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.Template.Controller.RegisterRoutes(group)
		modules.Sheet.Controller.RegisterTemplatePreviewRoute(group)
	})

	versions.register("/sheets", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.Sheet.Controller.RegisterRoutes(group)
		modules.Campaign.Controller.RegisterSheetRoutes(group)
		modules.LevelUp.Controller.RegisterRoutes(group, modules.LevelUp.CreateLimiter, modules.LevelUp.PreviewLimiter)
	})

	versions.register("/campaigns", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.Campaign.Controller.RegisterRoutes(group, rateLimit(modules.Campaign.JoinIPLimiter, emailLimiters{}, httpMetrics))
		group.GET("/:id/chat/messages", modules.Chat.Controller.History)
	})

	versions.register("/realtime", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		group.POST("/ticket", modules.Realtime.Controller.IssueTicket)
	})
	router.GET("/realtime/ws", modules.Realtime.Controller.Connect, requireAllowedOrigin(deps.Variables.CORSOrigins))

	versions.register("/generations", []echo.MiddlewareFunc{requireAuth, requireActive}, func(group *echo.Group) {
		modules.Generation.Controller.RegisterRoutes(group, modules.Generation.CreateLimiter, modules.Generation.ReadLimiter)
	})

	versions.register("/level-ups", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.LevelUp.Controller.RegisterReadRoutes(group)
	})

	versions.register("/me/llm-consent", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.LLMConsent.Controller.RegisterRoutes(group)
	})
	versions.register("/me", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.Plan.RegisterRoutes(group)
	})

	versions.register("/feedback", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		group.POST("", modules.Feedback.Submit)
	})

	versions.register("/billing", []echo.MiddlewareFunc{requireAuth, requireActive, limitUser}, func(group *echo.Group) {
		modules.Billing.Controller.RegisterRoutes(group)
	})
	router.POST("/billing/webhook", modules.Billing.Webhook.Receive)

	adminMiddleware := []echo.MiddlewareFunc{
		auth.AdminGate(modules.Auth.TokenManager, deps.Variables.AdminUserIDs, modules.activeAccounts()),
		limitUser,
	}
	versions.registerWithAliasAfter("/admin", adminMiddleware, func(group *echo.Group) {
		group.GET("/users/:id", modules.Admin.Controller.ViewByID)
		group.GET("/users", modules.Admin.Controller.ViewByEmail)
		group.POST("/users/:id/quota/reset", modules.Admin.Controller.ResetQuota)
		group.POST("/users/:id/comp", modules.Admin.Controller.GrantComp)
		group.POST("/users/:id/comp/revoke", modules.Admin.Controller.RevokeComp)
		group.POST("/users/:id/refund", modules.Admin.Controller.Refund)
		group.Any("/*", modules.Admin.Controller.NotFound)
	})

	versions.register("/licenses", nil, func(group *echo.Group) {
		group.GET("", modules.License.Controller.List)
	})

	router.GET(APIVersionPrefix+"/openapi.yaml", openAPISpecHandler())

	return router
}

func (m *Modules) activeAccounts() auth.ActiveAccountChecker {
	if m.ActiveAccounts != nil {
		return m.ActiveAccounts
	}
	return m.Auth.Service
}

func registerAuthRoutes(group *echo.Group, modules *Modules, origins []string, observer Observer) {
	authLimiter := modules.Auth.RateLimiter
	sessionLimiter := modules.Auth.SessionLimiter
	challengeController := NewChallengeController(modules.Auth.Service, observer)
	crossSite := requireSameSiteJSON(origins)

	group.POST("/register", modules.Auth.Controller.Register, crossSite, rateLimit(modules.Auth.RegisterIPLimiter, emailLimiters{
		perClient: modules.Auth.RegisterEmailLimiter,
		global:    modules.Auth.RegisterEmailGlobalLimiter,
	}, observer))
	group.POST("/login", modules.Auth.Controller.Login, crossSite, rateLimit(authLimiter, emailLimiters{
		perClient: modules.Auth.AccountLimiter,
		global:    modules.Auth.AccountGlobalLimiter,
	}, observer))
	group.POST("/refresh", modules.Auth.Controller.Refresh, rateLimit(sessionLimiter, emailLimiters{}, observer), requireAllowedOrigin(origins))
	group.GET("/csrf", modules.Auth.Controller.CSRF, rateLimit(sessionLimiter, emailLimiters{}, observer), requireAllowedOrigin(origins))
	group.POST("/logout", modules.Auth.Controller.Logout, rateLimit(sessionLimiter, emailLimiters{}, observer), requireAllowedOrigin(origins))

	group.POST("/challenge/verify", challengeController.Verify, crossSite, rateLimit(authLimiter, emailLimiters{}, observer))
	group.POST("/challenge/resend", challengeController.Resend, rateLimit(authLimiter, emailLimiters{}, observer))

	group.POST("/step-up", modules.Auth.Controller.IssueStepUp,
		auth.Middleware(modules.Auth.TokenManager),
		auth.RejectDeleting(modules.activeAccounts()),
		userRateLimit(modules.UserLimiter),
		rateLimit(authLimiter, emailLimiters{}, observer),
	)
	group.POST("/step-up/verify", modules.Auth.Controller.VerifyStepUp,
		auth.Middleware(modules.Auth.TokenManager),
		auth.RejectDeleting(modules.activeAccounts()),
		userRateLimit(modules.UserLimiter),
		rateLimit(authLimiter, emailLimiters{}, observer),
	)

	group.POST("/password/forgot", modules.Auth.Controller.ForgotPassword, rateLimit(authLimiter, emailLimiters{global: modules.Auth.PasswordResetEmailLimiter}, observer))
	group.POST("/password/reset", modules.Auth.Controller.ResetPassword, crossSite, rateLimit(authLimiter, emailLimiters{}, observer))

	group.GET("/me", modules.Auth.Controller.Me, auth.Middleware(modules.Auth.TokenManager), userRateLimit(modules.UserLimiter))

	group.POST("/me/deletion", modules.Auth.Controller.RequestAccountDeletion, auth.Middleware(modules.Auth.TokenManager), auth.RejectDeleting(modules.activeAccounts()), userRateLimit(modules.UserLimiter))
	group.DELETE("/me", modules.Auth.Controller.DeleteAccount, auth.Middleware(modules.Auth.TokenManager), userRateLimit(modules.UserLimiter))
}

func adminOptionsMask(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		path := c.Request().URL.Path
		if c.Request().Method == http.MethodOptions &&
			(path == "/admin" || strings.HasPrefix(path, "/admin/") ||
				path == "/v1/admin" || strings.HasPrefix(path, "/v1/admin/")) {
			return apperr.NewError(apperr.CodeNotFound, "not found", nil)
		}
		return next(c)
	}
}

func HTTPErrorHandler(c *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
		return
	}

	appErr := asAppErr(err)

	if appErr.RetryAfter > 0 {
		c.Response().Header().Set(echo.HeaderRetryAfter, strconv.Itoa(retryAfterSeconds(appErr.RetryAfter)))
	}

	_ = c.JSON(appErr.HttpStatus(), response.ErrorResponse{
		Error: response.ErrorBody{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}

func registerCSPReportRoute(router *echo.Echo, deps env.Env, limiter ratelimit.Allower, observer *metrics.Metrics) {
	controller := NewCSPReportController(deps.Logger, observer)

	router.POST("/csp-report", controller.Report, cspRateLimit(limiter))
}
