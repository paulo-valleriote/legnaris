package eval

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"

	"github.com/stretchr/testify/assert"
)

func barbarian() *sheet.Sheet {
	return &sheet.Sheet{TemplateID: levelup.TemplateID, Data: map[string]any{"identity": map[string]any{"class": "Barbarian", "level": 3}}}
}

func TestReportPasses(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Report)
		want   bool
	}{
		{name: "Happy path: a clean run", change: func(*Report) {}, want: true},
		{name: "Edge: one failure in ten", change: func(r *Report) { r.failed = 1 }, want: true},
		{name: "Error: two failures in ten", change: func(r *Report) { r.failed = 2 }},
		{name: "Error: a case did not run", change: func(r *Report) { r.ran = 9 }},
		{name: "Error: stopped at the cap", change: func(r *Report) { r.capped = true }},
		{name: "Error: a delivered job without a price", change: func(r *Report) { r.unpricedDelivered = 1 }},
		{name: "Edge: a failed job without a price is left out", change: func(r *Report) { r.unpriced, r.failed = 1, 1 }, want: true},
		{name: "Error: a delivered illegal option", change: func(r *Report) { r.illegal = 1 }},
		{name: "Error: a delivered invalid citation", change: func(r *Report) { r.badCitations = 1 }},
		{name: "Edge: the costliest job at the ceiling", change: func(r *Report) { r.costs = []float64{0.0032} }, want: true},
		{name: "Error: the costliest job above the ceiling", change: func(r *Report) { r.costs = []float64{0.001, 0.0033} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := &Report{ran: 10, costs: []float64{0.001}}
			tc.change(report)
			assert.Equal(t, tc.want, report.Write(io.Discard, 10, "", 0))
		})
	}
}

func TestReportAdd(t *testing.T) {
	passages := []rules.Passage{{ID: "p-alert", EntryID: "feat/alert"}}
	advice := func(option, passage string) assistant.Result {
		return assistant.Result{Advice: []assistant.Advice{{ChoiceID: "feat", Suggested: []string{"alert"}, Options: []assistant.Reason{{OptionID: option, PassageID: passage}}}}}
	}
	t.Run("Error: a delivered option or citation that is not legal is counted", func(t *testing.T) {
		report := NewReport(passages)
		for _, result := range []assistant.Result{advice("alert", "p-alert"), advice("made_up", "p-alert"), advice("alert", "made_up")} {
			report.Add(io.Discard, "a", barbarian(), result, Job{Cost: 0.001}, time.Second, nil)
		}
		assert.Equal(t, []int{3, 1, 3, 2}, []int{report.options, report.illegal, report.citations, report.badCitations})
	})
	t.Run("Error: the job the cap cut is reported, one that never called is not", func(t *testing.T) {
		report := NewReport(passages)
		var out strings.Builder
		report.Add(&out, "cut", barbarian(), assistant.Result{}, Job{Cost: 0.4}, time.Second, ErrSpendCap)
		report.Add(&out, "never", barbarian(), assistant.Result{}, Job{}, time.Second, ErrSpendCap)
		assert.False(t, report.Write(&out, 2, "", 0.4))
		assert.Contains(t, out.String(), "STOPPED at the spend cap")
		assert.Contains(t, out.String(), "max US$ 0.40000")
		assert.NotContains(t, out.String(), "never")
	})
	t.Run("Happy path: latency, tokens and priced costs are reported", func(t *testing.T) {
		report := NewReport(passages)
		var out strings.Builder
		for i := 1; i <= 3; i++ {
			report.Add(&out, "a", barbarian(), assistant.Result{}, Job{Cost: float64(i) / 10000, Tokens: i * 100}, time.Duration(i)*time.Second, nil)
		}
		report.Add(&out, "lost", barbarian(), assistant.Result{}, Job{Cost: 0.5, Unpriced: true}, time.Second, errors.New("timeout"))
		report.Write(&out, 4, "", 0.5006)
		for _, want := range []string{"p50 1s, p95 3s", "p50 100, max 300", "p50 US$ 0.00020, max US$ 0.00030 (1 jobs", "0 of them delivered"} {
			assert.Contains(t, out.String(), want)
		}
	})
	t.Run("Error: a delivered job without a price fails the run", func(t *testing.T) {
		report := NewReport(passages)
		report.Add(io.Discard, "a", barbarian(), assistant.Result{}, Job{Cost: 0.01, Reserved: 0.01, Unpriced: true}, time.Second, nil)
		assert.False(t, report.Write(io.Discard, 1, "", 0.01))
	})
	t.Run("Error: the known spend of a failed unpriced job counts in the worst case", func(t *testing.T) {
		report := NewReport(passages)
		var out strings.Builder
		for range 10 {
			report.Add(&out, "a", barbarian(), assistant.Result{}, Job{Cost: 0.001}, time.Second, nil)
		}
		report.Add(&out, "lost", barbarian(), assistant.Result{}, Job{Cost: 0.016, Reserved: 0.01, Unpriced: true}, time.Second, errors.New("timeout"))
		assert.False(t, report.Write(&out, 11, "", 0.026))
		assert.Contains(t, out.String(), "11 of 11 run, 1 failed")
		assert.Contains(t, out.String(), "US$ 1.8600 (310 jobs)")
	})
	t.Run("Happy path: percentiles over several jobs", func(t *testing.T) {
		values := []int{9, 1, 5, 3, 7, 2, 8, 4, 6, 10}
		assert.Equal(t, []int{5, 10, 10, 0}, []int{percentile(values, 50), percentile(values, 95), percentile(values, 100), percentile([]int{}, 50)})
	})
}
