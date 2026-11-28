package app_test

import (
	"net/http"
	"testing"

	"legnaris/backend/internal/app"
	"legnaris/backend/internal/campaign"
	campaignmocks "legnaris/backend/internal/campaign/mocks"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCampaignController_DisconnectsRealtimeOnLeaveAndRemove(t *testing.T) {
	t.Run("Happy path: leaving a campaign disconnects the caller", func(t *testing.T) {
		svc := campaignmocks.NewMockService(t)
		svc.EXPECT().Leave(mock.Anything, mock.MatchedBy(func(cmd campaign.LeaveCommand) bool {
			return cmd.CampaignID == campaignTestID && cmd.UserID == campaignTestUserID
		})).Return(nil).Once()

		var disconnectedCampaign, disconnectedUser string
		controller := app.NewCampaignController(svc).WithRealtimeDisconnect(func(campaignID, userID string) {
			disconnectedCampaign = campaignID
			disconnectedUser = userID
		})
		e := echo.New()
		e.HTTPErrorHandler = app.HTTPErrorHandler
		e.Use(withOwner(campaignTestUserID))
		controller.RegisterRoutes(e.Group("/campaigns"), passThroughMiddleware)

		rec := doCampaignRequest(t, e, http.MethodPost, "/campaigns/"+campaignTestID+"/leave", "")
		require.Equal(t, http.StatusNoContent, rec.Code)
		assert.Equal(t, campaignTestID, disconnectedCampaign)
		assert.Equal(t, campaignTestUserID, disconnectedUser)
	})

	t.Run("Happy path: removing a member disconnects the target", func(t *testing.T) {
		svc := campaignmocks.NewMockService(t)
		svc.EXPECT().Remove(mock.Anything, mock.MatchedBy(func(cmd campaign.RoleCommand) bool {
			return cmd.CampaignID == campaignTestID && cmd.ActorID == campaignTestUserID && cmd.TargetID == campaignTestTargetID
		})).Return(campaign.View{}, nil).Once()

		var disconnectedCampaign, disconnectedUser string
		controller := app.NewCampaignController(svc).WithRealtimeDisconnect(func(campaignID, userID string) {
			disconnectedCampaign = campaignID
			disconnectedUser = userID
		})
		e := echo.New()
		e.HTTPErrorHandler = app.HTTPErrorHandler
		e.Use(withOwner(campaignTestUserID))
		controller.RegisterRoutes(e.Group("/campaigns"), passThroughMiddleware)

		rec := doCampaignRequest(t, e, http.MethodPost, "/campaigns/"+campaignTestID+"/members/"+campaignTestTargetID+"/remove", "")
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, campaignTestID, disconnectedCampaign)
		assert.Equal(t, campaignTestTargetID, disconnectedUser)
	})
}
