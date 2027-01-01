package app

import (
	"context"
	"net/http"
	"time"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/json"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
)

const (
	levelUpCreatePerMinute  = 5
	levelUpPreviewPerMinute = 30
)

type LevelUpService interface {
	Create(ctx context.Context, cmd assistant.CreateCommand) (assistant.Created, error)
	Preview(ctx context.Context, cmd levelup.Command) (levelup.Simulation, error)
	Fetch(ctx context.Context, userID, id string) (assistant.View, error)
}

type LevelUpController struct {
	service LevelUpService
}

func NewLevelUpController(service LevelUpService) *LevelUpController {
	return &LevelUpController{service: service}
}

func (lc *LevelUpController) RegisterRoutes(group *echo.Group, create, preview ratelimit.Allower) {
	group.POST("/:id/level-up", lc.Create, userRateLimit(create))
	group.POST("/:id/level-up/preview", lc.Preview, userRateLimit(preview))
}

type createLevelUpRequest struct {
	Locale  string `json:"locale"`
	Request string `json:"request,omitempty"`
}

type createLevelUpResponse struct {
	ID   string        `json:"id,omitempty"`
	Plan *levelup.Plan `json:"plan,omitempty"`
}

type previewLevelUpRequest struct {
	Picks levelup.Picks `json:"picks"`
}

func (lc *LevelUpController) RegisterReadRoutes(group *echo.Group) {
	group.GET("/:id", lc.Get)
}

type levelUpView struct {
	ID        string             `json:"id"`
	SheetID   string             `json:"sheet_id"`
	Status    assistant.Status   `json:"status"`
	Step      assistant.Step     `json:"step"`
	ErrorCode string             `json:"error_code,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
	Stale     bool               `json:"stale"`
	Plan      *levelup.Plan      `json:"plan,omitempty"`
	Advice    []assistant.Advice `json:"advice,omitempty"`
}

func (lc *LevelUpController) Get(c *echo.Context) error {
	userID, ok := auth.UserID(c)
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, auth.MsgAuthorizationRequired, nil)
	}
	view, err := lc.service.Fetch(c.Request().Context(), userID, c.Param("id"))
	if err != nil {
		return err
	}
	return response.OK(c, levelUpView(view))
}

func (lc *LevelUpController) Create(c *echo.Context) error {
	userID, ok := auth.UserID(c)
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, auth.MsgAuthorizationRequired, nil)
	}
	var body createLevelUpRequest
	if err := json.Decode(c, &body); err != nil {
		return decodeError(err)
	}
	created, err := lc.service.Create(c.Request().Context(), assistant.CreateCommand{
		UserID:  userID,
		SheetID: c.Param("id"),
		Locale:  body.Locale,
		Request: body.Request,
	})
	if err != nil {
		return err
	}
	status := http.StatusAccepted
	if created.Plan != nil {
		status = http.StatusOK
	}
	return response.JSON(c, status, createLevelUpResponse{ID: created.JobID, Plan: created.Plan})
}

func (lc *LevelUpController) Preview(c *echo.Context) error {
	userID, ok := auth.UserID(c)
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, auth.MsgAuthorizationRequired, nil)
	}
	var body previewLevelUpRequest
	if err := json.Decode(c, &body); err != nil {
		return decodeError(err)
	}
	simulation, err := lc.service.Preview(c.Request().Context(), levelup.Command{
		SheetID: c.Param("id"),
		OwnerID: userID,
		Picks:   body.Picks,
	})
	if err != nil {
		return err
	}
	return response.OK(c, simulation)
}

type dailyResetter interface {
	ResetDaily(ctx context.Context, userID string) error
}

type levelUpUsageDeleter interface {
	DeleteDaily(ctx context.Context, userID, dayUTC string) error
}

type quotaAndLevelUpResetter struct {
	quota   dailyResetter
	levelUp levelUpUsageDeleter
	now     func() time.Time
}

func (r quotaAndLevelUpResetter) ResetDaily(ctx context.Context, userID string) error {
	if err := r.quota.ResetDaily(ctx, userID); err != nil {
		return err
	}
	return r.levelUp.DeleteDaily(ctx, userID, r.now().UTC().Format(time.DateOnly))
}
