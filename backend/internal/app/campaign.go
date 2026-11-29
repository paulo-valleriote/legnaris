package app

import (
	"context"
	"errors"
	"net/http"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/json"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
)

type CampaignModule struct {
	Controller    *CampaignController
	Service       campaign.Service
	JoinIPLimiter ratelimit.Allower
}

type CampaignController struct {
	service    campaign.Service
	disconnect func(campaignID, userID string)
}

func NewCampaignController(service campaign.Service) *CampaignController {
	return &CampaignController{service: service}
}

func (cc *CampaignController) WithRealtimeDisconnect(disconnect func(campaignID, userID string)) *CampaignController {
	cc.disconnect = disconnect
	return cc
}

func (cc *CampaignController) RegisterRoutes(group *echo.Group, joinIPLimit echo.MiddlewareFunc) {
	group.POST("", cc.Create)
	group.GET("", cc.ListMine)
	group.POST("/join", cc.Join, joinIPLimit)
	group.GET("/invite/:code", cc.PreviewInvite, joinIPLimit)
	group.POST("/invite/:code/preview", cc.PreviewInviteWithPassword, joinIPLimit)
	group.GET("/:id", cc.Fetch)
	group.POST("/:id/leave", cc.Leave)
	group.DELETE("/:id", cc.Delete)
	group.POST("/:id/members/:userId/promote", cc.Promote)
	group.POST("/:id/members/:userId/demote", cc.Demote)
	group.POST("/:id/members/:userId/remove", cc.Remove)
	group.PUT("/:id/character", cc.Link)
	group.DELETE("/:id/character", cc.Unlink)
	group.GET("/:id/sheets", cc.ListLinkedSheets)
	group.GET("/:id/sheets/:sheetId", cc.FetchLinkedSheet)
	group.PUT("/:id/npcs", cc.LinkNpc)
	group.DELETE("/:id/npcs/:sheetId", cc.UnlinkNpc)
	group.PUT("/:id/npcs/:sheetId/reveal", cc.RevealNpc)
	group.DELETE("/:id/npcs/:sheetId/reveal", cc.HideNpc)
	group.GET("/:id/npcs", cc.ListNpcLinks)
	group.GET("/:id/npcs/:sheetId", cc.FetchNpcSheet)
	group.POST("/:id/invite/rotate", cc.RotateInvite)
	group.PUT("/:id/password", cc.SetPassword)
	group.DELETE("/:id/password", cc.ClearPassword)
}

func (cc *CampaignController) Join(c *echo.Context) error {
	var cmd campaign.JoinCommand
	if err := json.Decode(c, &cmd); err != nil {
		return decodeError(err)
	}
	cmd.UserID, _ = auth.UserID(c)
	view, err := cc.service.JoinByCode(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) PreviewInvite(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	preview, err := cc.service.PreviewInvite(c.Request().Context(), campaign.PreviewInviteCommand{
		UserID: userID,
		Code:   c.Param("code"),
	})
	if err != nil {
		return err
	}
	return response.OK(c, preview)
}

type previewInviteRequest struct {
	Password string `json:"password"`
}

func (cc *CampaignController) PreviewInviteWithPassword(c *echo.Context) error {
	var body previewInviteRequest
	if c.Request().ContentLength != 0 {
		if err := json.Decode(c, &body); err != nil {
			return decodeError(err)
		}
	}
	userID, _ := auth.UserID(c)
	preview, err := cc.service.PreviewInvite(c.Request().Context(), campaign.PreviewInviteCommand{
		UserID:   userID,
		Code:     c.Param("code"),
		Password: body.Password,
	})
	if err != nil {
		return err
	}
	return response.OK(c, preview)
}

func (cc *CampaignController) RotateInvite(c *echo.Context) error {
	actorID, _ := auth.UserID(c)
	view, err := cc.service.RotateInviteCode(c.Request().Context(), campaign.InviteCommand{
		CampaignID: c.Param("id"),
		ActorID:    actorID,
	})
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) SetPassword(c *echo.Context) error {
	var cmd campaign.PasswordCommand
	if err := json.Decode(c, &cmd); err != nil {
		return decodeError(err)
	}
	cmd.ActorID, _ = auth.UserID(c)
	cmd.CampaignID = c.Param("id")
	view, err := cc.service.SetPassword(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) ClearPassword(c *echo.Context) error {
	actorID, _ := auth.UserID(c)
	view, err := cc.service.ClearPassword(c.Request().Context(), campaign.InviteCommand{
		CampaignID: c.Param("id"),
		ActorID:    actorID,
	})
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) Create(c *echo.Context) error {
	var cmd campaign.CreateCommand
	if err := json.Decode(c, &cmd); err != nil {
		return decodeError(err)
	}
	cmd.OwnerID, _ = auth.UserID(c)
	view, err := cc.service.Create(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	return response.Created(c, view)
}

func (cc *CampaignController) ListMine(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	summaries, err := cc.service.ListMine(c.Request().Context(), userID)
	if err != nil {
		return err
	}
	return response.OK(c, summaries)
}

func (cc *CampaignController) Fetch(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	view, err := cc.service.Fetch(c.Request().Context(), c.Param("id"), userID)
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) Leave(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	err := cc.service.Leave(c.Request().Context(), campaign.LeaveCommand{
		CampaignID: c.Param("id"),
		UserID:     userID,
	})
	if err != nil {
		return err
	}
	if cc.disconnect != nil {
		cc.disconnect(c.Param("id"), userID)
	}
	return c.NoContent(http.StatusNoContent)
}

func (cc *CampaignController) Link(c *echo.Context) error {
	var cmd campaign.LinkCommand
	if err := json.Decode(c, &cmd); err != nil {
		return decodeError(err)
	}
	cmd.CampaignID = c.Param("id")
	cmd.UserID, _ = auth.UserID(c)
	view, err := cc.service.Link(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) Unlink(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	view, err := cc.service.Unlink(c.Request().Context(), campaign.UnlinkCommand{
		CampaignID: c.Param("id"),
		UserID:     userID,
	})
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) ListLinkedSheets(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	summaries, err := cc.service.ListLinkedSheets(c.Request().Context(), c.Param("id"), userID)
	if err != nil {
		return err
	}
	return response.OK(c, summaries)
}

func (cc *CampaignController) FetchLinkedSheet(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	result, err := cc.service.ReadLinkedSheet(c.Request().Context(), campaign.ReadLinkedSheetQuery{
		CampaignID:  c.Param("id"),
		ViewerID:    userID,
		SheetID:     c.Param("sheetId"),
		IfNoneMatch: c.Request().Header.Get("If-None-Match"),
	})
	if err != nil {
		return err
	}
	c.Response().Header().Set("ETag", result.ETag)
	if result.NotModified {
		return c.NoContent(http.StatusNotModified)
	}
	return response.OK(c, result.Sheet.ToDTO())
}

func (cc *CampaignController) LinkNpc(c *echo.Context) error {
	var cmd campaign.LinkNpcCommand
	if err := json.Decode(c, &cmd); err != nil {
		return decodeError(err)
	}
	cmd.CampaignID = c.Param("id")
	cmd.UserID, _ = auth.UserID(c)
	view, err := cc.service.LinkNpc(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) UnlinkNpc(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	err := cc.service.UnlinkNpc(c.Request().Context(), campaign.UnlinkNpcCommand{
		CampaignID: c.Param("id"),
		UserID:     userID,
		SheetID:    c.Param("sheetId"),
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (cc *CampaignController) RevealNpc(c *echo.Context) error {
	return cc.setNpcRevealed(c, true)
}

func (cc *CampaignController) HideNpc(c *echo.Context) error {
	return cc.setNpcRevealed(c, false)
}

func (cc *CampaignController) setNpcRevealed(c *echo.Context, revealed bool) error {
	userID, _ := auth.UserID(c)
	view, err := cc.service.SetNpcRevealed(c.Request().Context(), campaign.RevealNpcCommand{
		CampaignID: c.Param("id"),
		UserID:     userID,
		SheetID:    c.Param("sheetId"),
		Revealed:   revealed,
	})
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

func (cc *CampaignController) ListNpcLinks(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	links, err := cc.service.ListNpcLinks(c.Request().Context(), c.Param("id"), userID)
	if err != nil {
		return err
	}
	return response.OK(c, links)
}

func (cc *CampaignController) FetchNpcSheet(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	result, err := cc.service.ReadNpcSheet(c.Request().Context(), campaign.ReadNpcSheetQuery{
		CampaignID:  c.Param("id"),
		ViewerID:    userID,
		SheetID:     c.Param("sheetId"),
		IfNoneMatch: c.Request().Header.Get("If-None-Match"),
	})
	if err != nil {
		return err
	}
	c.Response().Header().Set("ETag", result.ETag)
	if result.NotModified {
		return c.NoContent(http.StatusNotModified)
	}
	return response.OK(c, result.Sheet.ToDTO())
}

func (cc *CampaignController) Delete(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	err := cc.service.Delete(c.Request().Context(), campaign.DeleteCommand{
		CampaignID: c.Param("id"),
		ActorID:    userID,
	})
	if err != nil {
		return err
	}
	return response.JSON(c, http.StatusAccepted, campaignDeletionDTO{Status: campaign.StatusDeleting})
}

func (cc *CampaignController) Promote(c *echo.Context) error {
	return cc.changeRole(c, cc.service.Promote)
}

func (cc *CampaignController) Demote(c *echo.Context) error {
	return cc.changeRole(c, cc.service.Demote)
}

func (cc *CampaignController) Remove(c *echo.Context) error {
	if err := cc.changeRole(c, cc.service.Remove); err != nil {
		return err
	}
	if cc.disconnect != nil {
		cc.disconnect(c.Param("id"), c.Param("userId"))
	}
	return nil
}

func (cc *CampaignController) changeRole(c *echo.Context, apply func(context.Context, campaign.RoleCommand) (campaign.View, error)) error {
	actorID, _ := auth.UserID(c)
	view, err := apply(c.Request().Context(), campaign.RoleCommand{
		CampaignID: c.Param("id"),
		ActorID:    actorID,
		TargetID:   c.Param("userId"),
	})
	if err != nil {
		return err
	}
	return response.OK(c, view)
}

type campaignCharacterUnlinker struct {
	sheets sheet.Repository
}

func (u campaignCharacterUnlinker) UnlinkCharacter(ctx context.Context, campaignID, userID string) error {
	_, err := u.sheets.UnlinkOwnerCampaign(ctx, userID, campaignID)
	return err
}

func (cc *CampaignController) RegisterSheetRoutes(group *echo.Group) {
	group.GET("/:id/campaigns", cc.ListSheetCampaigns)
}

func (cc *CampaignController) ListSheetCampaigns(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	found, err := cc.service.ListSheetCampaigns(c.Request().Context(), campaign.ListSheetCampaignsQuery{
		ViewerID: userID,
		SheetID:  c.Param("id"),
	})
	if err != nil {
		return err
	}
	return response.OK(c, found)
}

type campaignDeletionDTO struct {
	Status campaign.Status `json:"status"`
}

type campaignNameLookup struct {
	users user.Repository
}

func (l campaignNameLookup) Username(ctx context.Context, userID string) (string, error) {
	found, err := l.users.FetchByID(ctx, userID)
	if errors.Is(err, user.ErrUserNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return found.Username, nil
}
