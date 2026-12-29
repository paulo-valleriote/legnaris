package sheet_test

import (
	"context"
	"testing"

	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/sheeterr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepository_WritesMatchOnlyTheOwner(t *testing.T) {
	const (
		sheetID = "01900000-0000-7000-8000-0000000000e1"
		owner   = "owner-write"
		other   = "owner-other"
	)
	ctx := context.Background()
	tests := []struct {
		name  string
		write func(repo sheet.Repository) error
	}{
		{name: "Error: a patch by another owner is not found", write: func(repo sheet.Repository) error {
			_, err := repo.PartialUpdate(ctx, sheetID, other, 0, map[string]any{"name": "Taken"})
			return err
		}},
		{name: "Error: a layout write by another owner is not found", write: func(repo sheet.Repository) error {
			return repo.UpdateLayout(ctx, sheetID, other, &sheet.Layout{SectionOrder: []string{"stats"}})
		}},
		{name: "Error: a delete by another owner is not found", write: func(repo sheet.Repository) error {
			return repo.DeleteByID(ctx, sheetID, other)
		}},
		{name: "Error: a campaign link by another owner matches nothing", write: func(repo sheet.Repository) error {
			linked, err := repo.LinkCampaign(ctx, sheetID, other, nil, campaignLinkA)
			if err == nil && !linked {
				return sheeterr.ErrSheetNotFound
			}
			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepositoryTest(t)
			require.NoError(t, repo.Create(ctx, &sheet.Sheet{ID: sheetID, TemplateID: "fantasy_v1", OwnerID: owner, Name: "Mine"}))
			before, err := repo.FetchByID(ctx, sheetID)
			require.NoError(t, err)

			require.ErrorIs(t, tc.write(repo), sheeterr.ErrSheetNotFound)

			after, err := repo.FetchByID(ctx, sheetID)
			require.NoError(t, err)
			assert.Equal(t, before, after)
		})
	}
}
