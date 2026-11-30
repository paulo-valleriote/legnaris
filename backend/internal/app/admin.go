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
	ViewByID(ctx context.Context, userID string) (admin.View, error)
	ViewByEmail(ctx context.Context, email string) (admin.View, error)
	ResetQuota(ctx context.Context, command admin.ResetQuotaCommand) (admin.ResetQuotaResult, error)
	GrantComp(ctx context.Context, command admin.GrantCompCommand) (admin.GrantCompResult, error)
	RevokeComp(ctx context.Context, command admin.RevokeCompCommand) (admin.RevokeCompResult, error)
	Refund(ctx context.Context, command admin.RefundCommand) (admin.RefundResult, error)
}

type AdminController struct {
	service AdminService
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
	view, err := c.service.ViewByID(ec.Request().Context(), ec.Param("id"))
	if err != nil {
		return err
	}
	return response.OK(ec, view)
}

func (c *AdminController) ViewByEmail(ec *echo.Context) error {
	view, err := c.service.ViewByEmail(ec.Request().Context(), ec.QueryParam("email"))
	if err != nil {
		return err
	}
	return response.OK(ec, view)
}

func (c *AdminController) ResetQuota(ec *echo.Context) error {
	var body adminReasonBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	result, err := c.service.ResetQuota(ec.Request().Context(), admin.ResetQuotaCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		Reason:       body.Reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	})
	if err != nil {
		return err
	}
	return response.OK(ec, result)
}

func (c *AdminController) GrantComp(ec *echo.Context) error {
	var body adminCompBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	result, err := c.service.GrantComp(ec.Request().Context(), admin.GrantCompCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		PlanID:       body.PlanID,
		ExpiresAt:    body.ExpiresAt,
		Reason:       body.Reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	})
	if err != nil {
		return err
	}
	return response.Created(ec, result)
}

func (c *AdminController) RevokeComp(ec *echo.Context) error {
	var body adminReasonBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	result, err := c.service.RevokeComp(ec.Request().Context(), admin.RevokeCompCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		Reason:       body.Reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	})
	if err != nil {
		return err
	}
	return response.OK(ec, result)
}

func (c *AdminController) Refund(ec *echo.Context) error {
	var body adminRefundBody
	if err := decodeError(json.Decode(ec, &body)); err != nil {
		return err
	}
	actor, _ := auth.UserID(ec)
	result, err := c.service.Refund(ec.Request().Context(), admin.RefundCommand{
		ActorUserID:  actor,
		TargetUserID: ec.Param("id"),
		Override:     body.Override,
		Reason:       body.Reason,
		RequestID:    ec.Response().Header().Get(echo.HeaderXRequestID),
		ClientIP:     ec.RealIP(),
	})
	if err != nil {
		return err
	}
	return response.JSON(ec, http.StatusAccepted, result)
}

func (c *AdminController) NotFound(*echo.Context) error {
	return apperr.NewError(apperr.CodeNotFound, "not found", nil)
}
