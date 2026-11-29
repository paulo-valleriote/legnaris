package campaign_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/campaign/campaigntest"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"
)

func (f linkMongoFixture) insertNamedCampaign(t *testing.T, ownerID, name string, status campaign.Status, gms int) campaign.Campaign {
	t.Helper()
	c := campaigntest.Build(t, gms, 1)
	c.Members[0].UserID = ownerID
	c.Name = name
	c.Status = status
	c.InviteCode = strings.ReplaceAll(campaigntest.NewID(t), "-", "")[:24]
	require.NoError(t, f.repo.Insert(f.ctx, &c))
	return c
}

func (f linkMongoFixture) insertSheetWith(t *testing.T, ownerID string, kind plan.SheetKind, campaignID *string, name string) sheet.Sheet {
	t.Helper()
	sh := sheet.Sheet{
		ID:         campaigntest.NewID(t),
		TemplateID: "dnd5e",
		OwnerID:    ownerID,
		Kind:       kind,
		Name:       name,
		CampaignID: campaignID,
		CreatedAt:  campaigntest.Now(),
		UpdatedAt:  campaigntest.Now(),
	}
	_, err := f.mdb.Collection("sheets").InsertOne(f.ctx, sh)
	require.NoError(t, err)
	return sh
}

func byName(found []campaign.SheetCampaign) []string {
	names := make([]string, 0, len(found))
	for _, item := range found {
		names = append(names, item.Name)
	}
	return names
}

func TestIntegration_ListSheetCampaigns(t *testing.T) {
	f := newLinkFixture(t)
	owner := campaigntest.NewID(t)
	alpha := f.insertNamedCampaign(t, owner, "Alpha", campaign.StatusActive, 1)
	beta := f.insertNamedCampaign(t, owner, "Beta", campaign.StatusActive, 0)
	gamma := f.insertNamedCampaign(t, owner, "Gamma", campaign.StatusDeleting, 0)
	delta := f.insertNamedCampaign(t, owner, "Delta", campaign.StatusActive, 0)
	otherGM := campaigntest.MembersWithRole(alpha, campaign.RoleGM)[0]
	playerA := campaigntest.MembersWithRole(alpha, campaign.RolePlayer)[0]
	playerB := campaigntest.MembersWithRole(beta, campaign.RolePlayer)[0]
	playerGamma := campaigntest.MembersWithRole(gamma, campaign.RolePlayer)[0]

	character := f.insertSheetWith(t, playerA, plan.KindCharacter, &alpha.ID, "Aria")
	deletingCharacter := f.insertSheetWith(t, playerGamma, plan.KindCharacter, &gamma.ID, "Nia")
	npc := f.insertSheetWith(t, owner, plan.KindNPC, nil, "Brom")

	for _, c := range []campaign.Campaign{alpha, beta, delta} {
		_, err := f.service.LinkNpc(f.ctx, campaign.LinkNpcCommand{CampaignID: c.ID, UserID: owner, SheetID: npc.ID})
		require.NoError(t, err)
	}
	_, _, err := f.links.Upsert(f.ctx, &campaign.SheetLink{
		ID:         campaigntest.NewID(t),
		CampaignID: gamma.ID,
		SheetID:    npc.ID,
		OwnerID:    owner,
		LinkedAt:   campaigntest.Now(),
	})
	require.NoError(t, err)
	_, err = f.service.SetNpcRevealed(f.ctx, campaign.RevealNpcCommand{
		CampaignID: beta.ID, UserID: owner, SheetID: npc.ID, Revealed: true,
	})
	require.NoError(t, err)

	t.Run("Happy path: the owner of a character sees its campaign with the player role", func(t *testing.T) {
		found, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: playerA, SheetID: character.ID,
		})
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, campaign.SheetCampaign{ID: alpha.ID, Name: "Alpha", Role: campaign.RolePlayer}, found[0])
	})

	t.Run("Happy path: a GM of the campaign sees the character sheet campaign in the GM role", func(t *testing.T) {
		found, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: otherGM, SheetID: character.ID,
		})
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, campaign.RoleGM, found[0].Role)
	})

	t.Run("Happy path: the owner of an NPC sees every active campaign sorted by name", func(t *testing.T) {
		found, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: owner, SheetID: npc.ID,
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"Alpha", "Beta", "Delta"}, byName(found))
		for _, item := range found {
			assert.Equal(t, campaign.RoleGM, item.Role)
		}
	})

	t.Run("Happy path: a player sees the revealed link only", func(t *testing.T) {
		found, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: playerB, SheetID: npc.ID,
		})
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, "Beta", found[0].Name)
		assert.Equal(t, campaign.RolePlayer, found[0].Role)
	})

	t.Run("Happy path: a GM who is not the owner sees the hidden link", func(t *testing.T) {
		found, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: otherGM, SheetID: npc.ID,
		})
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, "Alpha", found[0].Name)
		assert.Equal(t, campaign.RoleGM, found[0].Role)
	})

	t.Run("Edge: a deleting campaign is absent for the character owner", func(t *testing.T) {
		found, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: playerGamma, SheetID: deletingCharacter.ID,
		})
		require.NoError(t, err)
		assert.Empty(t, found)
	})

	t.Run("Error: a player never receives an unrevealed NPC link", func(t *testing.T) {
		_, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: playerA, SheetID: npc.ID,
		})
		requireAppErr(t, err, apperr.CodeNotFound)
	})

	t.Run("Error: a non-GM who does not own the character cannot read its campaigns", func(t *testing.T) {
		_, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: playerB, SheetID: character.ID,
		})
		requireAppErr(t, err, apperr.CodeNotFound)
	})

	t.Run("Error: a stranger gets not found", func(t *testing.T) {
		_, err := f.service.ListSheetCampaigns(f.ctx, campaign.ListSheetCampaignsQuery{
			ViewerID: campaigntest.NewID(t), SheetID: npc.ID,
		})
		requireAppErr(t, err, apperr.CodeNotFound)
	})
}
