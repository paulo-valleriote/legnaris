package campaign_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/campaign/campaigntest"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/sheeterr"
	"legnaris/backend/shared/apperr"
)

func linkedSheetOf(t *testing.T, campaignID, sheetID, ownerID string, revealed bool) campaign.SheetLink {
	t.Helper()
	return campaign.SheetLink{
		ID:         campaigntest.NewID(t),
		CampaignID: campaignID,
		SheetID:    sheetID,
		OwnerID:    ownerID,
		Revealed:   revealed,
		LinkedAt:   campaigntest.Now(),
	}
}

func TestListSheetCampaigns(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(t *testing.T) (*harness, string, string)
		want     []campaign.SheetCampaign
		wantCode apperr.Code
	}{
		{
			name: "Happy path: the owner of a character receives its campaign with the player role",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				character := sheetOf(t, player, base.TemplateID, plan.KindCharacter, strPtr(base.ID))
				h := newHarness(t)
				h.sheetReturns(character)
				h.loadAlways(base)
				return h, player, character.ID
			},
			want: []campaign.SheetCampaign{{ID: "", Name: "Curse of Strahd", Role: campaign.RolePlayer}},
		},
		{
			name: "Happy path: the owner of an NPC receives every active campaign sorted by name",
			setup: func(t *testing.T) (*harness, string, string) {
				first := campaigntest.Build(t, 0, 1)
				first.Name = "Alpha"
				second := campaigntest.Build(t, 0, 1)
				second.Name = "Beta"
				owner := campaigntest.OwnerID(first)
				second.Members[0].UserID = owner
				hidden := sheetOf(t, owner, first.TemplateID, plan.KindNPC, nil)
				h := newHarness(t)
				h.sheetReturns(hidden)
				h.loadAlways(first)
				h.loadAlways(second)
				h.links.EXPECT().ListBySheetID(mock.Anything, hidden.ID).Return([]campaign.SheetLink{
					linkedSheetOf(t, second.ID, hidden.ID, owner, false),
					linkedSheetOf(t, first.ID, hidden.ID, owner, false),
				}, nil).Once()
				return h, owner, hidden.ID
			},
			want: []campaign.SheetCampaign{
				{Name: "Alpha", Role: campaign.RoleGM},
				{Name: "Beta", Role: campaign.RoleGM},
			},
		},
		{
			name: "Edge: a deleting campaign is omitted for the owner",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				base.Status = campaign.StatusDeleting
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				character := sheetOf(t, player, base.TemplateID, plan.KindCharacter, strPtr(base.ID))
				h := newHarness(t)
				h.sheetReturns(character)
				h.loadAlways(base)
				return h, player, character.ID
			},
			want: []campaign.SheetCampaign{},
		},
		{
			name: "Happy path: a GM who does not own the Sheet sees an unrevealed NPC link",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 1, 0)
				owner := campaigntest.OwnerID(base)
				gm := campaigntest.MembersWithRole(base, campaign.RoleGM)[0]
				npc := sheetOf(t, owner, base.TemplateID, plan.KindNPC, nil)
				h := newHarness(t)
				h.sheetReturns(npc)
				h.loadAlways(base)
				h.links.EXPECT().ListBySheetID(mock.Anything, npc.ID).Return([]campaign.SheetLink{
					linkedSheetOf(t, base.ID, npc.ID, owner, false),
				}, nil).Once()
				return h, gm, npc.ID
			},
			want: []campaign.SheetCampaign{{Name: "Curse of Strahd", Role: campaign.RoleGM}},
		},
		{
			name: "Happy path: a player sees a revealed NPC link of another member",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				owner := campaigntest.OwnerID(base)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				npc := sheetOf(t, owner, base.TemplateID, plan.KindEnemy, nil)
				h := newHarness(t)
				h.sheetReturns(npc)
				h.loadAlways(base)
				h.links.EXPECT().ListBySheetID(mock.Anything, npc.ID).Return([]campaign.SheetLink{
					linkedSheetOf(t, base.ID, npc.ID, owner, true),
				}, nil).Once()
				return h, player, npc.ID
			},
			want: []campaign.SheetCampaign{{Name: "Curse of Strahd", Role: campaign.RolePlayer}},
		},
		{
			name: "Error: a player never receives an unrevealed NPC link",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				owner := campaigntest.OwnerID(base)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				npc := sheetOf(t, owner, base.TemplateID, plan.KindNPC, nil)
				h := newHarness(t)
				h.sheetReturns(npc)
				h.loadAlways(base)
				h.links.EXPECT().ListBySheetID(mock.Anything, npc.ID).Return([]campaign.SheetLink{
					linkedSheetOf(t, base.ID, npc.ID, owner, false),
				}, nil).Once()
				return h, player, npc.ID
			},
			wantCode: apperr.CodeNotFound,
		},
		{
			name: "Error: a non-GM who is not the owner cannot read another character's campaigns",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 2)
				players := campaigntest.MembersWithRole(base, campaign.RolePlayer)
				character := sheetOf(t, players[0], base.TemplateID, plan.KindCharacter, strPtr(base.ID))
				h := newHarness(t)
				h.sheetReturns(character)
				h.loadAlways(base)
				return h, players[1], character.ID
			},
			wantCode: apperr.CodeNotFound,
		},
		{
			name: "Error: a stranger gets not found",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				character := sheetOf(t, player, base.TemplateID, plan.KindCharacter, strPtr(base.ID))
				h := newHarness(t)
				h.sheetReturns(character)
				h.loadAlways(base)
				return h, campaigntest.NewID(t), character.ID
			},
			wantCode: apperr.CodeNotFound,
		},
		{
			name: "Edge: the owner of an unlinked character receives an empty list",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				character := sheetOf(t, player, base.TemplateID, plan.KindCharacter, nil)
				h := newHarness(t)
				h.sheetReturns(character)
				return h, player, character.ID
			},
			want: []campaign.SheetCampaign{},
		},
		{
			name: "Edge: a dangling campaign id on a character is omitted",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				missing := campaigntest.NewID(t)
				character := sheetOf(t, player, base.TemplateID, plan.KindCharacter, strPtr(missing))
				h := newHarness(t)
				h.sheetReturns(character)
				h.loadMissing(missing)
				return h, player, character.ID
			},
			want: []campaign.SheetCampaign{},
		},
		{
			name: "Error: a malformed Sheet id is a bad request",
			setup: func(t *testing.T) (*harness, string, string) {
				return newHarness(t), campaigntest.NewID(t), "not-a-uuid"
			},
			wantCode: apperr.CodeInvalidRequest,
		},
		{
			name: "Error: a missing viewer is unauthorized",
			setup: func(t *testing.T) (*harness, string, string) {
				return newHarness(t), "", campaigntest.NewID(t)
			},
			wantCode: apperr.CodeUnauthorized,
		},
		{
			name: "Error: a missing Sheet is not found",
			setup: func(t *testing.T) (*harness, string, string) {
				h := newHarness(t)
				missing := campaigntest.NewID(t)
				h.sheets.EXPECT().FetchByID(mock.Anything, missing).Return(nil, sheeterr.ErrSheetNotFound).Once()
				return h, campaigntest.NewID(t), missing
			},
			wantCode: apperr.CodeNotFound,
		},
		{
			name: "Error: a link store failure is internal",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				owner := campaigntest.OwnerID(base)
				npc := sheetOf(t, owner, base.TemplateID, plan.KindNPC, nil)
				h := newHarness(t)
				h.sheetReturns(npc)
				h.links.EXPECT().ListBySheetID(mock.Anything, npc.ID).Return(nil, errors.New("store down")).Once()
				return h, owner, npc.ID
			},
			wantCode: apperr.CodeInternal,
		},
		{
			name: "Error: a campaign store failure is internal",
			setup: func(t *testing.T) (*harness, string, string) {
				base := campaigntest.Build(t, 0, 1)
				player := campaigntest.MembersWithRole(base, campaign.RolePlayer)[0]
				character := sheetOf(t, player, base.TemplateID, plan.KindCharacter, strPtr(base.ID))
				h := newHarness(t)
				h.sheetReturns(character)
				h.repo.EXPECT().FetchByID(mock.Anything, base.ID).Return(nil, errors.New("store down")).Once()
				return h, player, character.ID
			},
			wantCode: apperr.CodeInternal,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, viewer, sheetID := tc.setup(t)
			found, err := h.service().ListSheetCampaigns(context.Background(), campaign.ListSheetCampaignsQuery{
				ViewerID: viewer,
				SheetID:  sheetID,
			})
			if tc.wantCode != "" {
				requireAppErr(t, err, tc.wantCode)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, found, "an empty answer is a list, never null")
			if len(tc.want) > 0 && tc.want[0].ID == "" {
				for i := range found {
					tc.want[i].ID = found[i].ID
				}
			}
			assert.Equal(t, tc.want, found)
		})
	}
}
