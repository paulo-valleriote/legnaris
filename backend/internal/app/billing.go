package app

import (
	"context"
	"io"
	"net/http"
	"time"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/billing"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
)

type checkoutView struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type BillingController struct {
	svc           *billing.Service
	stepUp        StepUpVerifier
	stepUpEnabled bool
	log           logger.StructuredLogger
}

type StepUpVerifier interface {
	ConsumeStepUp(ctx context.Context, userID, action, token string) error
}

func NewBillingController(svc *billing.Service) *BillingController {
	return &BillingController{svc: svc}
}

func (c *BillingController) WithStepUp(verifier StepUpVerifier, enabled bool, log logger.StructuredLogger) *BillingController {
	c.stepUp = verifier
	c.stepUpEnabled = enabled
	c.log = log
	return c
}

func (c *BillingController) RegisterRoutes(group *echo.Group) {
	group.POST("/checkout", c.Checkout)
	group.POST("/portal", c.Portal)
	group.POST("/cancel", c.Cancel, c.stepUpGuard(auth.StepUpActionCancel))
	group.POST("/refund", c.Refund, c.stepUpGuard(auth.StepUpActionRefund))
}

func (c *BillingController) stepUpGuard(action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ec *echo.Context) error {
			userID, _ := auth.UserID(ec)
			if c.stepUp == nil || !c.stepUpEnabled {
				if c.log != nil {
					c.log.Info(ec.Request().Context(), "step_up disabled",
						logger.Attribute{Key: "user_id", Value: userID},
						logger.Attribute{Key: "action", Value: action},
					)
				}
				return next(ec)
			}
			if err := c.stepUp.ConsumeStepUp(ec.Request().Context(), userID, action, ec.Request().Header.Get(auth.StepUpHeader)); err != nil {
				return err
			}
			return next(ec)
		}
	}
}

func (c *BillingController) Checkout(ec *echo.Context) error {
	userID, ok := auth.UserID(ec)
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, auth.MsgAuthorizationRequired, nil)
	}
	out, err := c.svc.Checkout(ec.Request().Context(), userID)
	if err != nil {
		return err
	}
	return response.OK(ec, checkoutView{URL: out.URL, ExpiresAt: out.ExpiresAt})
}

const (
	billingSignatureHeader = "Stripe-Signature"
	billingWebhookMaxBody  = 64 * 1024
)

type BillingWebhookController struct {
	inbox *billing.Inbox
}

func NewBillingWebhookController(inbox *billing.Inbox) *BillingWebhookController {
	return &BillingWebhookController{inbox: inbox}
}

func (c *BillingWebhookController) Receive(ec *echo.Context) error {
	body := http.MaxBytesReader(ec.Response(), ec.Request().Body, billingWebhookMaxBody)
	defer func() { _ = body.Close() }()
	payload, err := io.ReadAll(body)
	if err != nil {
		return apperr.NewError(apperr.CodeInvalidRequest, billing.MsgInvalidWebhook, err)
	}
	if err := c.inbox.Receive(ec.Request().Context(), payload, ec.Request().Header.Get(billingSignatureHeader)); err != nil {
		return err
	}
	return ec.NoContent(http.StatusOK)
}
