package campaign

import (
	"context"
	"errors"
	"sort"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/sheeterr"
)

type SheetCampaign struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role Role   `json:"role"`
}

type ListSheetCampaignsQuery struct {
	ViewerID string
	SheetID  string
}

func (s *ServiceImpl) ListSheetCampaigns(ctx context.Context, q ListSheetCampaignsQuery) ([]SheetCampaign, error) {
	if err := requireUser(q.ViewerID); err != nil {
		return nil, err
	}
	if err := requireSheetID(q.SheetID); err != nil {
		return nil, err
	}
	stored, err := s.sheets.FetchByID(ctx, q.SheetID)
	if errors.Is(err, sheeterr.ErrSheetNotFound) {
		return nil, sheetNotFound()
	}
	if err != nil {
		return nil, internalError(MsgSheetRead, err)
	}
	owner := stored.OwnerID == q.ViewerID
	found := make([]SheetCampaign, 0, 1)
	switch {
	case stored.Kind == plan.KindCharacter:
		found, err = s.characterSheetCampaigns(ctx, stored.CampaignID, q.ViewerID, owner)
	case linkableKind(stored.Kind):
		found, err = s.linkedSheetCampaigns(ctx, stored.ID, q.ViewerID, owner)
	default:
		if !owner {
			return nil, sheetNotFound()
		}
	}
	if err != nil {
		return nil, err
	}
	if found == nil {
		found = make([]SheetCampaign, 0)
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].Name != found[j].Name {
			return found[i].Name < found[j].Name
		}
		return found[i].ID < found[j].ID
	})
	if len(found) == 0 && !owner {
		return nil, sheetNotFound()
	}
	return found, nil
}

func (s *ServiceImpl) characterSheetCampaigns(ctx context.Context, campaignID *string, viewerID string, owner bool) ([]SheetCampaign, error) {
	if campaignID == nil {
		return nil, nil
	}
	c, err := s.repository.FetchByID(ctx, *campaignID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, internalError(MsgCampaignRead, err)
	}
	member, ok := c.MemberOf(viewerID)
	if !c.Active() || !ok || (!owner && member.Role != RoleGM) {
		return nil, nil
	}
	return []SheetCampaign{{ID: c.ID, Name: c.Name, Role: member.Role}}, nil
}

func (s *ServiceImpl) linkedSheetCampaigns(ctx context.Context, sheetID, viewerID string, owner bool) ([]SheetCampaign, error) {
	links, err := s.links.ListBySheetID(ctx, sheetID)
	if err != nil {
		return nil, internalError(MsgLinkRead, err)
	}
	found := make([]SheetCampaign, 0, len(links))
	for _, link := range links {
		c, err := s.repository.FetchByID(ctx, link.CampaignID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, internalError(MsgCampaignRead, err)
		}
		if !c.Active() {
			continue
		}
		member, ok := c.MemberOf(viewerID)
		if !ok {
			continue
		}
		if !owner && member.Role != RoleGM && !link.Revealed {
			continue
		}
		found = append(found, SheetCampaign{ID: c.ID, Name: c.Name, Role: member.Role})
	}
	return found, nil
}
