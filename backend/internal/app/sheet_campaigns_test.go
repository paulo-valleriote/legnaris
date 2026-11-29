package app_test

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/app"
	"legnaris/backend/internal/campaign"
	campaignmocks "legnaris/backend/internal/campaign/mocks"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/response"
)

func newSheetCampaignsRouter(svc campaign.Service) http.Handler {
	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	e.Use(withOwner(campaignTestUserID))
	app.NewCampaignController(svc).RegisterSheetRoutes(e.Group("/sheets"))
	return e
}

func sheetCampaignsPath() string {
	return "/sheets/" + campaignTestSheetID + "/campaigns"
}

func TestSheetRoutes_ListCampaigns(t *testing.T) {
	svc := campaignmocks.NewMockService(t)
	svc.EXPECT().ListSheetCampaigns(mock.Anything, campaign.ListSheetCampaignsQuery{
		ViewerID: campaignTestUserID,
		SheetID:  campaignTestSheetID,
	}).Return([]campaign.SheetCampaign{
		{ID: campaignTestID, Name: "Curse of Strahd", Role: campaign.RoleGM},
		{ID: campaignTestTargetID, Name: "Waterdeep", Role: campaign.RolePlayer},
	}, nil).Once()

	rec := doCampaignRequest(t, newSheetCampaignsRouter(svc), http.MethodGet, sheetCampaignsPath(), "")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t,
		`{"data":[{"id":"`+campaignTestID+`","name":"Curse of Strahd","role":"gm"},`+
			`{"id":"`+campaignTestTargetID+`","name":"Waterdeep","role":"player"}]}`,
		rec.Body.String())
}

func TestSheetRoutes_ListCampaignsReturnsAJSONListWhenEmpty(t *testing.T) {
	svc := campaignmocks.NewMockService(t)
	svc.EXPECT().ListSheetCampaigns(mock.Anything, mock.Anything).
		Return([]campaign.SheetCampaign{}, nil).Once()

	rec := doCampaignRequest(t, newSheetCampaignsRouter(svc), http.MethodGet, sheetCampaignsPath(), "")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":[]}`, rec.Body.String())
}

func TestSheetRoutes_ListCampaignsCoexistsWithTheSheetDetail(t *testing.T) {
	svc := campaignmocks.NewMockService(t)
	svc.EXPECT().ListSheetCampaigns(mock.Anything, mock.Anything).
		Return([]campaign.SheetCampaign{}, nil).Once()

	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	group := e.Group("/sheets")
	group.GET("/:id", func(c *echo.Context) error { return response.OK(c, "detail") })
	app.NewCampaignController(svc).RegisterSheetRoutes(group)

	rec := doCampaignRequest(t, e, http.MethodGet, sheetCampaignsPath(), "")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":[]}`, rec.Body.String())
}

func TestSheetRoutes_ListCampaignsErrorsMapToHTTPStatus(t *testing.T) {
	tests := []struct {
		name   string
		code   apperr.Code
		status int
	}{
		{"Error: a hidden or foreign Sheet is 404", apperr.CodeNotFound, http.StatusNotFound},
		{"Error: a malformed Sheet id is 400", apperr.CodeInvalidRequest, http.StatusBadRequest},
		{"Error: a missing viewer is 401", apperr.CodeUnauthorized, http.StatusUnauthorized},
		{"Error: a storage failure is 500", apperr.CodeInternal, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := campaignmocks.NewMockService(t)
			svc.EXPECT().ListSheetCampaigns(mock.Anything, mock.Anything).
				Return(nil, apperr.NewError(tc.code, "refused", nil)).Once()

			rec := doCampaignRequest(t, newSheetCampaignsRouter(svc), http.MethodGet, sheetCampaignsPath(), "")
			assert.Equal(t, tc.status, rec.Code)
			assert.Equal(t, string(tc.code), campaignErrorCode(t, rec))
		})
	}
}
