package app

import (
	"context"
	"net/http"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/auth"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/json"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
)

type AdminService interface {
	ViewByID(ctx context.Context, command admin.ViewByIDCommand) (admin.View, error)
	ViewByEmail(ctx context.Context, command admin.ViewByEmailCommand) (admin.View, error)
	PrecheckResetQuota(ctx context.Context, command admin.ResetQuotaCommand) error
	PrecheckGrantComp(ctx context.Context, command admin.GrantCompCommand) error
	PrecheckRevokeComp(ctx context.Context, command admin.RevokeCompCommand) error
	PrecheckRefund(ctx context.Context, command admin.RefundCommand) error
	ResetQuota(ctx context.Context, command admin.ResetQuotaCommand) (admin.ResetQuotaResult, error)
	GrantComp(ctx context.Context, command admin.GrantCompCommand) (admin.GrantCompResult, error)
	RevokeComp(ctx context.Context, command admin.RevokeCompCommand) (admin.RevokeCompResult, error)
	Refund(ctx context.Context, command admin.RefundCommand) (admin.RefundResult, error)
}

type AdminController struct {
	service AdminService
	stepUp  StepUpVerifier
}

func (c *AdminController) WithStepUp(verifier StepUpVerifier) *AdminController {
	c.stepUp = verifier
	return c
}

func (c *AdminController) requireStepUp(ctx context.Context, actorID, token string) error {
	if c.stepUp == nil {
		return apperr.NewError(apperr.CodeInternal, "step-up is unavailable", nil)
	}
	return c.stepUp.ConsumeStepUp(ctx, actorID, auth.StepUpActionAdminWrite, token)
}

func (c *AdminController) reasonCommand(ec *echo.Context) (string, string, string, error) {
	var body adminReasonBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return "", "", "", err
	}
	actor, _ := auth.UserID(ec)
	return actor, ec.Param("id"), body.Reason, nil
}

type adminReasonBody struct {
	Reason string `json:"reason"`
}

type adminCompBody struct {
	PlanID    string    `json:"planId"`
	ExpiresAt time.Time `json:"expiresAt"`
	Reason    string    `json:"reason"`
}

type adminRefundBody struct {
	Override bool   `json:"override"`
	Reason   string `json:"reason"`
}

func NewAdminController(service AdminService) *AdminController {
	return &AdminController{service: service}
}

func (c *AdminController) ViewByID(ec *echo.Context) error {
	actor, _ := auth.UserID(ec)
	view, err := c.service.ViewByID(ec.Request().Context(), admin.ViewByIDCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	})
	if err != nil {
		return err
	}
	return response.OK(ec, view)
}

func (c *AdminController) ViewByEmail(ec *echo.Context) error {
	actor, _ := auth.UserID(ec)
	view, err := c.service.ViewByEmail(ec.Request().Context(), admin.ViewByEmailCommand{
		ActorUserID: actor,
		Email:       ec.QueryParam("email"),
		RequestID:   ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:    ec.RealIP(),
	})
	if err != nil {
		return err
	}
	return response.OK(ec, view)
}

func (c *AdminController) writeWithStepUp(
	ec *echo.Context,
	precheck func(context.Context) error,
	apply func(context.Context) (any, error),
	status int,
) error {
	ctx := ec.Request().Context()
	if err := precheck(ctx); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	if err := c.requireStepUp(ctx, actor, ec.Request().Header.Get(auth.StepUpHeader)); err != nil {
		return err
	}
	result, err := apply(ctx)
	if err != nil {
		return err
	}
	return response.JSON(ec, status, result)
}

func (c *AdminController) ResetQuota(ec *echo.Context) error {
	actor, targetID, reason, err := c.reasonCommand(ec)
	if err != nil {
		return err
	}
	command := admin.ResetQuotaCommand{
		ActorUserID:  actor,
		TargetUserID: targetID,
		Reason:       reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	}
	return c.writeWithStepUp(ec,
		func(ctx context.Context) error { return c.service.PrecheckResetQuota(ctx, command) },
		func(ctx context.Context) (any, error) { return c.service.ResetQuota(ctx, command) },
		http.StatusOK,
	)
}

func (c *AdminController) GrantComp(ec *echo.Context) error {
	var body adminCompBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	command := admin.GrantCompCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		PlanID:       body.PlanID,
		ExpiresAt:    body.ExpiresAt,
		Reason:       body.Reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	}
	return c.writeWithStepUp(ec,
		func(ctx context.Context) error { return c.service.PrecheckGrantComp(ctx, command) },
		func(ctx context.Context) (any, error) { return c.service.GrantComp(ctx, command) },
		http.StatusCreated,
	)
}

func (c *AdminController) RevokeComp(ec *echo.Context) error {
	actor, targetID, reason, err := c.reasonCommand(ec)
	if err != nil {
		return err
	}
	command := admin.RevokeCompCommand{
		ActorUserID:  actor,
		TargetUserID: targetID,
		Reason:       reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	}
	return c.writeWithStepUp(ec,
		func(ctx context.Context) error { return c.service.PrecheckRevokeComp(ctx, command) },
		func(ctx context.Context) (any, error) { return c.service.RevokeComp(ctx, command) },
		http.StatusOK,
	)
}

func (c *AdminController) Refund(ec *echo.Context) error {
	var body adminRefundBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	command := admin.RefundCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		Override:     body.Override,
		Reason:       body.Reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	}
	return c.writeWithStepUp(ec,
		func(ctx context.Context) error { return c.service.PrecheckRefund(ctx, command) },
		func(ctx context.Context) (any, error) { return c.service.Refund(ctx, command) },
		http.StatusAccepted,
	)
}

func (c *AdminController) NotFound(*echo.Context) error {
	return apperr.NewError(apperr.CodeNotFound, "not found", nil)
}
