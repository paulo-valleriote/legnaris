package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
	sharedjson "legnaris/backend/shared/json"
)

const (
	measureFirstAttempt = 1
	measureSummaryError = "output rejected after "
	measureMaxLine      = 64 << 20
)

type measuredTemplate struct {
	kind     plan.SheetKind
	template string
}

var measuredTemplates = []measuredTemplate{
	{kind: plan.KindCharacter, template: "fifth_character_v1"},
	{kind: plan.KindNPC, template: "fifth_stat_block_v1"},
	{kind: plan.KindEnemy, template: "fifth_stat_block_v1"},
}

type layerTokens struct {
	Preamble int `json:"preamble"`
	Brief    int `json:"brief"`
	Guidance int `json:"guidance"`
	Fields   int `json:"fields"`
	Schema   int `json:"schema"`
	Total    int `json:"total"`
}

type traceCase struct {
	kind  string
	calls int
}

type kindCalls struct {
	Cases            int         `json:"cases"`
	Calls            int         `json:"calls"`
	MaxCalls         int         `json:"max_calls"`
	Histogram        map[int]int `json:"calls_histogram"`
	PromptTokens     int         `json:"prompt_tokens"`
	PromptPerCall    int         `json:"prompt_tokens_per_call"`
	CompletionTokens int         `json:"completion_tokens"`
}

func estimateTokens(text string) int {
	return (utf8.RuneCountInString(text) + 3) / 4
}

func measureLayers() (map[string]layerTokens, error) {
	out := make(map[string]layerTokens, len(measuredTemplates))
	for _, m := range measuredTemplates {
		tmpl, _, err := loadTemplate(m.template)
		if err != nil {
			return nil, err
		}
		layers, err := generation.MeasurePromptLayers(tmpl, m.kind)
		if err != nil {
			return nil, err
		}
		tokens := layerTokens{
			Preamble: estimateTokens(layers.Preamble),
			Brief:    estimateTokens(layers.Brief),
			Guidance: estimateTokens(layers.Guidance),
			Fields:   estimateTokens(layers.Fields),
			Schema:   estimateTokens(layers.Schema),
		}
		tokens.Total = tokens.Preamble + tokens.Brief + tokens.Guidance + tokens.Fields + tokens.Schema
		out[string(m.kind)] = tokens
	}
	return out, nil
}

func summarizeTraces(paths []string) (map[string]*kindCalls, error) {
	totals := map[string]*kindCalls{}
	for _, path := range paths {
		if err := summarizeTraceFile(path, totals); err != nil {
			return nil, err
		}
	}
	for _, total := range totals {
		if total.Calls > 0 {
			total.PromptPerCall = total.PromptTokens / total.Calls
		}
	}
	return totals, nil
}

func isDeterministicFallback(entry traceEntry) bool {
	return entry.Status == traceStatusSuccess && entry.FinishReason == "" && entry.RawOutput == ""
}

func summarizeTraceFile(path string, totals map[string]*kindCalls) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 1<<20), measureMaxLine)
	var open *traceCase
	var previous traceEntry
	finish := func() {
		if open == nil {
			return
		}
		total := kindTotals(totals, open.kind)
		total.Cases++
		total.Calls += open.calls
		total.Histogram[open.calls]++
		if open.calls > total.MaxCalls {
			total.MaxCalls = open.calls
		}
		open = nil
	}
	for scanner.Scan() {
		var entry traceEntry
		if err := sharedjson.DecodeBytes(scanner.Bytes(), &entry); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if strings.HasPrefix(entry.Error, measureSummaryError) || isDeterministicFallback(entry) {
			continue
		}
		sameGeneration := previous.Status == traceStatusToolRound && previous.Concept == entry.Concept && previous.Seed == entry.Seed
		if open == nil || (entry.Attempt == measureFirstAttempt && !sameGeneration) || open.kind != entry.Kind {
			finish()
			open = &traceCase{kind: entry.Kind}
		}
		previous = entry
		open.calls++
		total := kindTotals(totals, entry.Kind)
		total.PromptTokens += entry.PromptTokens
		total.CompletionTokens += entry.CompletionTokens
	}
	finish()
	return scanner.Err()
}

func kindTotals(totals map[string]*kindCalls, kind string) *kindCalls {
	total, ok := totals[kind]
	if !ok {
		total = &kindCalls{Histogram: map[int]int{}}
		totals[kind] = total
	}
	return total
}

func printLayers(stdout, stderr io.Writer) int {
	tokens, err := measureLayers()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	return writeMeasureJSON(stdout, stderr, tokens)
}

func printTraceSummary(paths []string, stdout, stderr io.Writer) int {
	if len(paths) == 0 {
		_, _ = fmt.Fprintln(stderr, "geneval: -trace-summary needs one or more trace files")
		return 2
	}
	totals, err := summarizeTraces(paths)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	return writeMeasureJSON(stdout, stderr, totals)
}

func writeMeasureJSON(stdout, stderr io.Writer, value any) int {
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	return 0
}
