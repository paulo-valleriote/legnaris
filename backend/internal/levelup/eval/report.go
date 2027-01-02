package eval

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"
)

const (
	subscriptionUSD = 6.79
	maxShare        = 0.15
	maxFailedShare  = 0.10
	jobsPerMonth    = assistant.DailyStarts * 31
)

type Report struct {
	passages                                  map[string]string
	ran, failed, unpriced, unpricedDelivered  int
	options, illegal, citations, badCitations int
	raw, rawBad, cited, badCited              int
	unreadable, refused, rejected             int
	capped                                    bool
	floor                                     float64
	latencies                                 []time.Duration
	costs                                     []float64
	tokens                                    []int
}

func NewReport(passages []rules.Passage) *Report {
	entries := map[string]string{}
	for _, passage := range passages {
		entries[passage.ID] = passage.EntryID
	}
	return &Report{passages: entries}
}

func (r *Report) Add(out io.Writer, id string, stored *sheet.Sheet, result assistant.Result, job Job, latency time.Duration, cause error) {
	if errors.Is(cause, ErrSpendCap) {
		r.capped = true
		if job.Cost == 0 {
			return
		}
	}
	r.ran++
	r.raw, r.rawBad, r.unreadable = r.raw+job.Raw, r.rawBad+job.RawBad, r.unreadable+job.Unreadable
	r.cited, r.badCited, r.refused = r.cited+job.Cited, r.badCited+job.BadCited, r.refused+job.Refused
	r.latencies = append(r.latencies, latency)
	r.tokens = append(r.tokens, job.Tokens)
	switch {
	case !job.Unpriced:
		r.costs = append(r.costs, job.Cost)
	default:
		r.unpriced++
		r.floor = max(r.floor, job.Cost-job.Reserved)
		if cause == nil {
			r.unpricedDelivered++
		}
	}
	status := "ok"
	if cause != nil {
		r.failed++
		status = "failed: " + cause.Error()
		if errors.Is(cause, assistant.ErrAdviceRejected) {
			r.rejected++
		}
	} else {
		r.check(stored, result)
	}
	_, _ = fmt.Fprintf(out, "- %s: %s, %s, %d tokens, US$ %.5f\n", id, status, latency.Round(time.Millisecond), job.Tokens, job.Cost)
}

func (r *Report) check(stored *sheet.Sheet, result assistant.Result) {
	picks := levelup.Picks{}
	for _, advice := range result.Advice {
		picks[advice.ChoiceID] = advice.Suggested
	}
	plan, err := levelup.PlanSheet(stored, picks)
	for _, advice := range result.Advice {
		i := slices.IndexFunc(plan.Choices, func(c levelup.Choice) bool { return c.ID == advice.ChoiceID })
		for _, reason := range advice.Options {
			r.options++
			if err != nil || i < 0 || !slices.ContainsFunc(plan.Choices[i].Options, func(o levelup.Option) bool { return o.ID == reason.OptionID }) {
				r.illegal++
			}
			if reason.PassageID == "" {
				continue
			}
			r.citations++
			entry, known := r.passages[reason.PassageID]
			if !known || !levelup.Cites(plan, advice.ChoiceID, reason.OptionID, entry) {
				r.badCitations++
			}
		}
	}
}

func (r *Report) Write(out io.Writer, total int, setup string, spent float64) bool {
	share := func(part, whole int) float64 { return 100 * float64(part) / float64(max(whole, 1)) }
	worst := r.worst()
	stopped := ""
	if r.capped {
		stopped = "\n- STOPPED at the spend cap: the run is incomplete"
	}
	_, _ = fmt.Fprintf(out, `
## Level-up eval (%s, %s)%s
- Cases: %d of %d run, %d failed (at most %.0f%%)
- Delivered options: %d, illegal %d (%.1f%%)
- Delivered citations: %d (%.1f%% of options), invalid %d
- Raw model errors before the filter: %d of %d option ids not offered (%.1f%%), %d of %d passage ids not searched (%.1f%%)
- Raw answers: %d unreadable, %d refused and repaired, %d jobs rejected
- Latency per job: p50 %s, p95 %s
- Tokens per job: p50 %d, max %d
- Cost per job: p50 US$ %.5f, max US$ %.5f (%d jobs with a call without a price left out, %d of them delivered)
- Worst case per month: US$ %.4f (%d jobs), %.1f%% of US$ %.2f, target at most %.0f%%
- Spend counted against the cap, all runs: US$ %.5f
`, assistant.PromptVersion, setup, stopped, r.ran, total, r.failed, 100*maxFailedShare,
		r.options, r.illegal, share(r.illegal, r.options),
		r.citations, share(r.citations, r.options), r.badCitations,
		r.rawBad, r.raw, share(r.rawBad, r.raw), r.badCited, r.cited, share(r.badCited, r.cited),
		r.unreadable, r.refused, r.rejected,
		percentile(r.latencies, 50).Round(time.Millisecond), percentile(r.latencies, 95).Round(time.Millisecond),
		percentile(r.tokens, 50), percentile(r.tokens, 100),
		percentile(r.costs, 50), percentile(r.costs, 100), r.unpriced, r.unpricedDelivered,
		worst, jobsPerMonth, 100*worst/subscriptionUSD, subscriptionUSD, 100*maxShare, spent)
	return r.passes(total)
}

func (r *Report) passes(total int) bool {
	return r.ran == total && !r.capped && r.unpricedDelivered == 0 && r.illegal == 0 && r.badCitations == 0 &&
		float64(r.failed) <= maxFailedShare*float64(r.ran) && r.worst() <= maxShare*subscriptionUSD
}

func (r *Report) worst() float64 {
	return max(percentile(r.costs, 100), r.floor) * jobsPerMonth
}

func percentile[T interface {
	~int | ~int64 | ~float64
}](values []T, p int) T {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	return sorted[(len(sorted)*p+99)/100-1]
}
