package sheet_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/sheeterr"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func newRepositoryTest(t *testing.T) sheet.Repository {
	t.Helper()

	repo, _ := newRepositoryTestWithDB(t)
	return repo
}

func newRepositoryTestWithDB(t *testing.T) (sheet.Repository, *mongo.Database) {
	t.Helper()

	log := logger.NewLogger(slog.LevelError)
	mdb := dbtest.Database(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))

	return sheet.NewRepository(mdb, log), mdb
}

func TestRepository_OwnerScopedReadsAndWrites(t *testing.T) {
	repo := newRepositoryTest(t)
	ctx := context.Background()

	t.Run("Happy path: create then fetch by owner and by id", func(t *testing.T) {
		created := &sheet.Sheet{
			ID:         "01900000-0000-7000-8000-0000000000a1",
			TemplateID: "fantasy_v1",
			OwnerID:    "owner-a",
			Name:       "Owned",
			Data:       map[string]any{"stats": map[string]any{"dexterity": 14.0}},
		}
		require.NoError(t, repo.Create(ctx, created))

		byOwner, err := repo.FetchByOwnerID(ctx, "owner-a")
		require.NoError(t, err)
		assert.Equal(t, created.ID, byOwner.ID)
		assert.Equal(t, "owner-a", byOwner.OwnerID)

		byID, err := repo.FetchByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, byID.ID)
	})

	t.Run("Edge: an unknown owner has no sheet", func(t *testing.T) {
		found, err := repo.FetchByOwnerID(ctx, "owner-nobody")
		assert.Nil(t, found)
		assert.ErrorIs(t, err, sheeterr.ErrSheetNotFound)
	})

	t.Run("Happy path: delete removes the owner's sheet and the second delete misses", func(t *testing.T) {
		require.NoError(t, repo.DeleteByID(ctx, "01900000-0000-7000-8000-0000000000a1", "owner-a"))

		_, err := repo.FetchByID(ctx, "01900000-0000-7000-8000-0000000000a1")
		require.ErrorIs(t, err, sheeterr.ErrSheetNotFound)

		err = repo.DeleteByID(ctx, "01900000-0000-7000-8000-0000000000a1", "owner-a")
		assert.ErrorIs(t, err, sheeterr.ErrSheetNotFound)
	})
}

func TestRepository_UpdateLayout(t *testing.T) {
	repo := newRepositoryTest(t)
	ctx := context.Background()

	const (
		sheetID   = "01900000-0000-7000-8000-0000000000b1"
		missingID = "01900000-0000-7000-8000-0000000000b2"
	)
	seed := func(t *testing.T) {
		t.Helper()
		_ = repo.DeleteByID(ctx, sheetID, "owner-layout")
		require.NoError(t, repo.Create(ctx, &sheet.Sheet{
			ID:         sheetID,
			TemplateID: "fantasy_v1",
			OwnerID:    "owner-layout",
			Name:       "Layout",
			Data:       map[string]any{"stats": map[string]any{"dexterity": 14.0}},
		}))
	}
	layoutA := &sheet.Layout{
		SectionOrder: []string{"stats", "identity"},
		Pinned:       []string{"stats.dexterity"},
	}

	t.Run("Edge: a sheet that never had a layout reads back nil", func(t *testing.T) {
		seed(t)
		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Nil(t, stored.Layout)
	})

	t.Run("Error: an unknown sheet is ErrSheetNotFound", func(t *testing.T) {
		err := repo.UpdateLayout(ctx, missingID, "owner-layout", layoutA)
		assert.ErrorIs(t, err, sheeterr.ErrSheetNotFound)
	})

	t.Run("Happy path: the layout round-trips and no other field changes", func(t *testing.T) {
		seed(t)
		before, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)

		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))

		after, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, layoutA, after.Layout)
		assert.Equal(t, before.Data, after.Data)
		assert.Equal(t, before.Name, after.Name)
		assert.Equal(t, before.OwnerID, after.OwnerID)
		assert.Equal(t, before.UpdatedAt, after.UpdatedAt, "a layout write must not touch updated_at")
	})

	t.Run("Edge: re-putting the same layout is idempotent", func(t *testing.T) {
		seed(t)
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, layoutA, stored.Layout)
	})

	t.Run("Edge: a second layout replaces the first instead of merging", func(t *testing.T) {
		seed(t)
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", &sheet.Layout{Pinned: []string{"stats.strength"}}))

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, &sheet.Layout{Pinned: []string{"stats.strength"}}, stored.Layout)
	})

	t.Run("Edge: a nil layout resets to none", func(t *testing.T) {
		seed(t)
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", nil))

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Nil(t, stored.Layout)
	})

	t.Run("Edge: a data PartialUpdate keeps the layout and a layout write keeps the data", func(t *testing.T) {
		seed(t)
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))
		require.NoError(t, putErr(repo.PartialUpdate(ctx, sheetID, "owner-layout", 0, map[string]any{
			"data": map[string]any{"stats": map[string]any{"dexterity": 18.0}},
		})))
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA))

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, layoutA, stored.Layout)
		assert.Equal(t, map[string]any{"stats": map[string]any{"dexterity": 18.0}}, stored.Data)
	})

	t.Run("Edge: concurrent data and layout writes both land", func(t *testing.T) {
		seed(t)

		var wg sync.WaitGroup
		errs := make(chan error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			errs <- putErr(repo.PartialUpdate(ctx, sheetID, "owner-layout", 0, map[string]any{
				"data": map[string]any{"stats": map[string]any{"dexterity": 20.0}},
			}))
		}()
		go func() {
			defer wg.Done()
			errs <- repo.UpdateLayout(ctx, sheetID, "owner-layout", layoutA)
		}()
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, layoutA, stored.Layout)
		assert.Equal(t, map[string]any{"stats": map[string]any{"dexterity": 20.0}}, stored.Data)
	})
}

func putErr(_ int64, err error) error {
	return err
}

func TestRepository_PartialUpdateVersion(t *testing.T) {
	const (
		sheetID     = "01900000-0000-7000-8000-0000000000c1"
		legacyID    = "01900000-0000-7000-8000-0000000000c2"
		missingID   = "01900000-0000-7000-8000-0000000000c3"
		raceSheetID = "01900000-0000-7000-8000-0000000000c4"
	)
	repo, mdb := newRepositoryTestWithDB(t)
	ctx := context.Background()

	seed := func(t *testing.T, id string) {
		t.Helper()
		_ = repo.DeleteByID(ctx, id, "owner-version-"+id)
		require.NoError(t, repo.Create(ctx, &sheet.Sheet{
			ID:         id,
			TemplateID: "fantasy_v1",
			OwnerID:    "owner-version-" + id,
			Name:       "Version",
			Data:       map[string]any{"stats": map[string]any{"dexterity": 14.0}},
		}))
	}
	dexterityUpdate := func(value float64) map[string]any {
		return map[string]any{"data": map[string]any{"stats": map[string]any{"dexterity": value}}}
	}

	t.Run("Happy path: a created sheet starts at version 0 and a matching write bumps it to 1", func(t *testing.T) {
		seed(t, sheetID)
		before, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		require.Equal(t, int64(0), before.Version)

		require.NoError(t, putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 0, dexterityUpdate(18))))

		after, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, int64(1), after.Version)
		assert.Equal(t, map[string]any{"stats": map[string]any{"dexterity": 18.0}}, after.Data)
	})

	t.Run("Edge: a stale expected version is ErrVersionConflict and writes nothing", func(t *testing.T) {
		seed(t, sheetID)
		require.NoError(t, putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 0, dexterityUpdate(18))))

		err := putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 0, dexterityUpdate(20)))
		require.ErrorIs(t, err, sheeterr.ErrVersionConflict)

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		assert.Equal(t, int64(1), stored.Version)
		assert.Equal(t, map[string]any{"stats": map[string]any{"dexterity": 18.0}}, stored.Data)
	})

	t.Run("Edge: replaying an already-applied write with its old version conflicts", func(t *testing.T) {
		seed(t, sheetID)
		require.NoError(t, putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 0, dexterityUpdate(18))))
		require.NoError(t, putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 1, dexterityUpdate(19))))

		err := putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 1, dexterityUpdate(18)))
		assert.ErrorIs(t, err, sheeterr.ErrVersionConflict)
	})

	t.Run("Edge: a future expected version conflicts", func(t *testing.T) {
		seed(t, sheetID)

		err := putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 5, dexterityUpdate(18)))
		assert.ErrorIs(t, err, sheeterr.ErrVersionConflict)
	})

	t.Run("Edge: an unknown sheet reports ErrSheetNotFound, not a retryable conflict", func(t *testing.T) {
		_, err := repo.PartialUpdate(ctx, missingID, "owner-version-"+missingID, 0, dexterityUpdate(18))
		require.ErrorIs(t, err, sheeterr.ErrSheetNotFound)
		assert.NotErrorIs(t, err, sheeterr.ErrVersionConflict)
	})

	t.Run("Happy path: PartialUpdate returns the version it stored", func(t *testing.T) {
		seed(t, sheetID)

		version, err := repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 0, dexterityUpdate(18))
		require.NoError(t, err)
		assert.Equal(t, int64(1), version)

		version, err = repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 1, dexterityUpdate(19))
		require.NoError(t, err)
		assert.Equal(t, int64(2), version)
	})

	t.Run("Error: a failed CAS returns version 0 with the conflict error", func(t *testing.T) {
		seed(t, sheetID)

		version, err := repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 7, dexterityUpdate(18))
		require.ErrorIs(t, err, sheeterr.ErrVersionConflict)
		assert.Equal(t, int64(0), version)
	})

	t.Run("Edge: a legacy sheet without a version field matches expected 0 and becomes version 1", func(t *testing.T) {
		seed(t, legacyID)
		_, err := mdb.Collection("sheets").UpdateOne(ctx,
			bson.D{{Key: "_id", Value: legacyID}},
			bson.M{"$unset": bson.M{"version": ""}})
		require.NoError(t, err)

		require.NoError(t, putErr(repo.PartialUpdate(ctx, legacyID, "owner-version-"+legacyID, 0, dexterityUpdate(18))))

		stored, err := repo.FetchByID(ctx, legacyID)
		require.NoError(t, err)
		assert.Equal(t, int64(1), stored.Version)
	})

	t.Run("Edge: a layout write leaves the version alone, so a PATCH expecting it still lands", func(t *testing.T) {
		seed(t, sheetID)
		require.NoError(t, repo.UpdateLayout(ctx, sheetID, "owner-version-"+sheetID, &sheet.Layout{Pinned: []string{"stats.dexterity"}}))

		stored, err := repo.FetchByID(ctx, sheetID)
		require.NoError(t, err)
		require.Equal(t, int64(0), stored.Version)

		require.NoError(t, putErr(repo.PartialUpdate(ctx, sheetID, "owner-version-"+sheetID, 0, dexterityUpdate(18))))
	})

	t.Run("Edge: concurrent writers with the same expected version let exactly one win", func(t *testing.T) {
		seed(t, raceSheetID)

		const writers = 8
		var wg sync.WaitGroup
		results := make(chan error, writers)
		for range writers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				results <- putErr(repo.PartialUpdate(ctx, raceSheetID, "owner-version-"+raceSheetID, 0, dexterityUpdate(18)))
			}()
		}
		wg.Wait()
		close(results)

		var wins, conflicts int
		for err := range results {
			switch {
			case err == nil:
				wins++
			case errors.Is(err, sheeterr.ErrVersionConflict):
				conflicts++
			default:
				t.Fatalf("unexpected error: %v", err)
			}
		}
		assert.Equal(t, 1, wins)
		assert.Equal(t, writers-1, conflicts)

		stored, err := repo.FetchByID(ctx, raceSheetID)
		require.NoError(t, err)
		assert.Equal(t, int64(1), stored.Version)
	})
}

func TestRepository_NewestSheetOrdering(t *testing.T) {
	repo := newRepositoryTest(t)
	ctx := context.Background()
	base := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	t.Run("Happy path: fetch and list return the most recently updated sheet first", func(t *testing.T) {
		sheets := []*sheet.Sheet{
			{ID: "01900000-0000-7000-8000-0000000000a1", TemplateID: "fantasy_v1", OwnerID: "owner-order", Kind: plan.KindCharacter, Name: "Oldest", CreatedAt: base, UpdatedAt: base},
			{ID: "01900000-0000-7000-8000-0000000000a2", TemplateID: "fantasy_v1", OwnerID: "owner-order", Kind: plan.KindCharacter, Name: "Newer", CreatedAt: base, UpdatedAt: base.Add(time.Minute)},
			{ID: "01900000-0000-7000-8000-0000000000a3", TemplateID: "fantasy_v1", OwnerID: "owner-order", Kind: plan.KindCharacter, Name: "Tie newest id", CreatedAt: base, UpdatedAt: base.Add(time.Minute)},
		}
		for _, item := range sheets {
			require.NoError(t, repo.Create(ctx, item))
		}

		fetched, err := repo.FetchByOwnerID(ctx, "owner-order")
		require.NoError(t, err)
		assert.Equal(t, "01900000-0000-7000-8000-0000000000a3", fetched.ID, "equal updated_at is broken by _id desc")

		listed, err := repo.ListByOwnerKind(ctx, "owner-order", plan.KindCharacter)
		require.NoError(t, err)
		require.Len(t, listed, 3)
		assert.Equal(t, []string{
			"01900000-0000-7000-8000-0000000000a3",
			"01900000-0000-7000-8000-0000000000a2",
			"01900000-0000-7000-8000-0000000000a1",
		}, []string{listed[0].ID, listed[1].ID, listed[2].ID})
	})
}
