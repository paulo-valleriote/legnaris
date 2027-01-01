package assistant

import (
	"context"
	"errors"
	"fmt"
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
	view.Plan, view.Advice, view.Stale = revalidate(stored, *job.Result)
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
	picks := levelup.Picks{}
	pending := slices.Clone(result.Advice)
	kept := []Advice{}
	stale := false
	for progressed := true; progressed; {
		progressed = false
		for i := 0; i < len(pending); i++ {
			at := slices.IndexFunc(current.Choices, func(c levelup.Choice) bool { return c.ID == pending[i].ChoiceID })
			if at < 0 {
				continue
			}
			advice, dropped := legalAdvice(pending[i], current.Choices[at])
			stale = stale || dropped
			if len(advice.Suggested) > 0 {
				picks[advice.ChoiceID] = advice.Suggested
				next, err := levelup.PlanSheet(stored, picks)
				if err != nil {
					delete(picks, advice.ChoiceID)
					advice.Suggested, stale = []string{}, true
				} else {
					current = next
				}
			}
			kept = append(kept, advice)
			pending = slices.Delete(pending, i, i+1)
			i--
			progressed = true
		}
	}
	return &current, kept, stale || len(pending) > 0
}

func legalAdvice(advice Advice, choice levelup.Choice) (Advice, bool) {
	illegal := func(id string) bool {
		return !slices.ContainsFunc(choice.Options, func(o levelup.Option) bool { return o.ID == id })
	}
	suggested := slices.DeleteFunc(slices.Clone(advice.Suggested), illegal)
	options := slices.DeleteFunc(slices.Clone(advice.Options), func(r Reason) bool { return illegal(r.OptionID) })
	dropped := len(suggested) != len(advice.Suggested) || len(options) != len(advice.Options)
	return Advice{ChoiceID: advice.ChoiceID, Suggested: suggested, Options: options}, dropped
}
