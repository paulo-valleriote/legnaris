package assistant

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
)

const MsgJobNotFound = "level up not found"

var errNoResult = errors.New("succeeded level up job has no result")

type View struct {
	ID        string
	SheetID   string
	Status    Status
	Step      Step
	ErrorCode string
	CreatedAt time.Time
	Stale     bool
	Plan      *levelup.Plan
	Advice    []Advice
}

type Allowance struct {
	Used      int
	Remaining int
	ResetsAt  time.Time
}

func (s *Service) Fetch(ctx context.Context, userID, id string) (View, error) {
	if !s.cfg.Enabled {
		return View{}, apperr.NewError(apperr.CodeProviderUnavailable, MsgDisabled, nil)
	}
	if err := s.requirePaid(ctx, userID); err != nil {
		return View{}, err
	}
	if err := idgen.Validate(id); err != nil {
		return View{}, apperr.NewError(apperr.CodeNotFound, MsgJobNotFound, err)
	}
	job, err := s.deps.Store.FindOwned(ctx, userID, id)
	if errors.Is(err, ErrNotFound) {
		return View{}, apperr.NewError(apperr.CodeNotFound, MsgJobNotFound, err)
	}
	if err != nil {
		return View{}, apperr.NewError(apperr.CodeInternal, MsgUnavailable, err)
	}
	if !job.ExpiresAt.After(s.now()) {
		return View{}, apperr.NewError(apperr.CodeNotFound, MsgJobNotFound, ErrNotFound)
	}
	view := View{
		ID: job.ID, SheetID: job.SheetID, Status: job.Status, Step: job.Step,
		ErrorCode: job.ErrorCode, CreatedAt: job.CreatedAt,
	}
	if job.Status != StatusSucceeded {
		return view, nil
	}
	if job.Result == nil {
		return View{}, apperr.NewError(apperr.CodeInternal, MsgUnavailable, fmt.Errorf("level up job %s: %w", job.ID, errNoResult))
	}
	stored, err := s.deps.Sheets.FetchByID(ctx, job.SheetID, userID)
	if err != nil {
		return View{}, err
	}
	plan, advice, dropped := revalidate(stored, *job.Result)
	view.Plan, view.Advice = plan, advice
	view.Stale = plan == nil || (dropped && int(stored.Version) != job.SheetVersion)
	return view, nil
}

func (s *Service) Allowance(ctx context.Context, userID string) (Allowance, error) {
	now := s.now().UTC()
	usage, err := s.deps.Store.DailyUsage(ctx, userID, now.Format(time.DateOnly))
	if err != nil {
		return Allowance{}, apperr.NewError(apperr.CodeInternal, MsgUnavailable, err)
	}
	y, m, d := now.Date()
	return Allowance{
		Used:      usage.Requests,
		Remaining: max(0, min(DailyRequests-usage.Requests, DailyStarts-usage.Starts)),
		ResetsAt:  time.Date(y, m, d+1, 0, 0, 0, 0, time.UTC),
	}, nil
}

func revalidate(stored *sheet.Sheet, result Result) (*levelup.Plan, []Advice, bool) {
	current, err := levelup.PlanSheet(stored, nil)
	if err != nil || current.Class != result.Class || current.From != result.From {
		return nil, nil, true
	}
	picks, refused := applySuggested(stored, &current, result.Advice)
	kept := []Advice{}
	stale := refused
	for _, advice := range result.Advice {
		choice, ok := choiceOf(current, advice.ChoiceID)
		if !ok {
			stale = true
			continue
		}
		options := slices.DeleteFunc(slices.Clone(advice.Options), func(r Reason) bool {
			return !slices.ContainsFunc(choice.Options, func(o levelup.Option) bool { return o.ID == r.OptionID })
		})
		stale = stale || len(options) != len(advice.Options)
		suggested := append([]string{}, picks[advice.ChoiceID]...)
		kept = append(kept, Advice{ChoiceID: advice.ChoiceID, Suggested: suggested, Options: options})
	}
	return &current, kept, stale
}

func choiceOf(plan levelup.Plan, id string) (levelup.Choice, bool) {
	at := slices.IndexFunc(plan.Choices, func(c levelup.Choice) bool { return c.ID == id })
	if at < 0 {
		return levelup.Choice{}, false
	}
	return plan.Choices[at], true
}

func applySuggested(stored *sheet.Sheet, current *levelup.Plan, advice []Advice) (levelup.Picks, bool) {
	picks := levelup.Picks{}
	left := make([][]string, len(advice))
	for i := range advice {
		left[i] = slices.Clone(advice[i].Suggested)
	}
	for progressed := true; progressed; {
		progressed = false
		for i := range advice {
			id := advice[i].ChoiceID
			for j := 0; j < len(left[i]); j++ {
				trial := maps.Clone(picks)
				trial[id] = append(slices.Clone(picks[id]), left[i][j])
				next, err := levelup.PlanSheet(stored, trial)
				if err != nil {
					continue
				}
				picks, *current = trial, next
				left[i] = slices.Delete(left[i], j, j+1)
				j--
				progressed = true
			}
		}
	}
	return picks, slices.ContainsFunc(left, func(refused []string) bool { return len(refused) > 0 })
}
