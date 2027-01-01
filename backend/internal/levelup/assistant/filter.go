package assistant

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/sheet"
)

func (a *Advisor) check(stored *sheet.Sheet, picks levelup.Picks, pending []levelup.Choice, answer map[string]answeredChoice) (levelup.Picks, levelup.Plan, []string) {
	trial := maps.Clone(picks)
	var problems []string
	for _, choice := range pending {
		suggested := answer[choice.ID].Suggested
		if len(suggested) < choice.Count {
			problems = append(problems, fmt.Sprintf("choice %s needs %d suggested ids", choice.ID, choice.Count))
			continue
		}
		for _, id := range suggested {
			explained := slices.ContainsFunc(answer[choice.ID].Options, func(r Reason) bool {
				_, usable := a.usable(r.Text)
				return r.OptionID == id && usable
			})
			if !explained {
				problems = append(problems, fmt.Sprintf("choice %s needs an allowed reason for each suggested id", choice.ID))
				break
			}
		}
		trial[choice.ID] = suggested
	}
	if len(problems) > 0 {
		return nil, levelup.Plan{}, problems
	}
	next, err := levelup.PlanSheet(stored, trial)
	if err != nil {
		return nil, levelup.Plan{}, []string{"the suggested ids are not legal together: " + errorCause(err)}
	}
	return trial, next, nil
}

func errorCause(err error) string {
	if cause := errors.Unwrap(err); cause != nil {
		return cause.Error()
	}
	return err.Error()
}

func (a *Advisor) filter(final levelup.Plan, picks levelup.Picks, reasons map[string][]Reason) []Advice {
	kept := []Advice{}
	for _, choice := range final.Choices {
		given, answered := reasons[choice.ID]
		if !answered {
			continue
		}
		suggested := picks[choice.ID]
		options := []Reason{}
		seen := map[string]bool{}
		alternatives := 0
		for _, reason := range given {
			legal := slices.ContainsFunc(choice.Options, func(o levelup.Option) bool { return o.ID == reason.OptionID })
			picked := slices.Contains(suggested, reason.OptionID)
			if !legal || seen[reason.OptionID] || (!picked && alternatives >= maxAlternatives) {
				continue
			}
			text, usable := a.usable(reason.Text)
			if !usable {
				continue
			}
			entry, known := a.entries[reason.PassageID]
			if !known || !levelup.Cites(final, choice.ID, reason.OptionID, entry) {
				reason.PassageID = ""
			}
			reason.Text = text
			seen[reason.OptionID] = true
			if !picked {
				alternatives++
			}
			options = append(options, reason)
		}
		kept = append(kept, Advice{ChoiceID: choice.ID, Suggested: slices.Clone(suggested), Options: options})
	}
	return kept
}

func (a *Advisor) usable(reason string) (string, bool) {
	text := clean(reason)
	_, denied := generation.ContainsDeniedTerm(text, a.denylist)
	return text, text != "" && !denied
}

func clean(text string) string {
	visible := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	runes := []rune(strings.Join(strings.Fields(visible), " "))
	if len(runes) > maxReasonRunes {
		runes = runes[:maxReasonRunes]
	}
	return string(runes)
}
