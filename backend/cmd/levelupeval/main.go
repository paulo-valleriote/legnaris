package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/eval"
	"legnaris/backend/internal/llm"
	llmfactory "legnaris/backend/internal/llm/factory"
	"legnaris/backend/internal/llm/openrouter"
	"legnaris/backend/internal/platform/ollama"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/logger"
)

const maxRefusals = 3

type options struct {
	cases, ledger, ollamaURL string
	maxCost                  float64
	limit                    int
}

type clientFactory func(llmfactory.Config) (llm.Client, error)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr, llmfactory.New))
}

func run(ctx context.Context, args []string, getenv func(string) string, out, errOut io.Writer, newClient clientFactory) int {
	var o options
	cache, _ := os.UserCacheDir()
	flags := flag.NewFlagSet("levelupeval", flag.ContinueOnError)
	flags.SetOutput(errOut)
	flags.StringVar(&o.cases, "cases", "evals/levelup/cases.json", "level-up cases")
	flags.StringVar(&o.ledger, "ledger", filepath.Join(cache, "legnaris-level-up-eval-cost"), "spend of every run, so reruns share the cap")
	flags.StringVar(&o.ollamaURL, "ollama", "", "Ollama address; empty searches rules by text only")
	flags.Float64Var(&o.maxCost, "max-cost", eval.MaxCapUSD, "spend cap in US$, at most 1")
	flags.IntVar(&o.limit, "limit", 0, "run only the first cases; 0 runs all")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	passed, err := evaluate(ctx, o, getenv, out, newClient)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "levelupeval:", err)
		return 1
	}
	if !passed {
		return 1
	}
	return 0
}

func evaluate(ctx context.Context, o options, getenv func(string) string, out io.Writer, newClient clientFactory) (bool, error) {
	cases, err := eval.LoadCases(o.cases)
	if err != nil {
		return false, err
	}
	total := len(cases)
	if o.limit > 0 {
		cases = cases[:min(o.limit, len(cases))]
	}
	log := logger.NewLogger(slog.Level(100))
	config, err := clientConfig(getenv, log)
	if err != nil {
		return false, err
	}
	if config.Model != openrouter.DefaultModel {
		return false, fmt.Errorf("the spend cap assumes the price of %s, not of %s", openrouter.DefaultModel, config.Model)
	}
	client, err := newClient(config)
	if err != nil {
		return false, err
	}
	corpus, err := rules.Load()
	if err != nil {
		return false, err
	}
	search, fallbacks, err := retriever(ctx, corpus, o.ollamaURL)
	if err != nil {
		return false, err
	}
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	if err != nil {
		return false, err
	}
	meter, err := eval.NewMeter(client, o.ledger, o.maxCost)
	if err != nil {
		return false, err
	}
	defer func() { _ = meter.Close() }()
	report := eval.NewReport(corpus.Passages)
	var refusals streak
	for _, c := range cases {
		stored, err := eval.BuildSheet(registry, c)
		if err != nil {
			return false, fmt.Errorf("case %s: %w", c.ID, err)
		}
		sheets := eval.NewSheets(registry, stored, log)
		started := time.Now()
		advised, err := assistant.NewAdvisor(meter, sheets, search, corpus.Passages).Advise(ctx, assistant.AdviseCommand{
			UserID: eval.OwnerID, SheetID: eval.SheetID, Locale: c.Locale, Request: c.Request,
		})
		report.Add(out, c.ID, stored, advised.Result, meter.TakeJob(), time.Since(started), err)
		if refusals.stop(err) {
			break
		}
	}
	setup := fmt.Sprintf("model %s, reasoning %s, search: %s", config.Model, config.ReasoningEffort, searchMode(o.ollamaURL, *fallbacks))
	passed := report.Write(out, total, setup, meter.Spent())
	return asProduction(out, o.ollamaURL != "" && *fallbacks == 0) && passed, nil
}

type streak int

func (s *streak) stop(err error) bool {
	if errors.Is(err, llm.ErrPermanent) && !errors.Is(err, llm.ErrInvalidOutput) {
		*s++
	} else {
		*s = 0
	}
	return *s == maxRefusals || errors.Is(err, eval.ErrSpendCap)
}

func searchMode(ollamaURL string, fallbacks fallbackCount) string {
	if ollamaURL == "" {
		return "text only"
	}
	return fmt.Sprintf("embeddings, %d fallbacks to text", fallbacks)
}

func asProduction(out io.Writer, embedded bool) bool {
	if !embedded {
		_, _ = fmt.Fprintln(out, "- Not a pass: production searches with embeddings, and this run did not for every question")
	}
	return embedded
}

func clientConfig(getenv func(string) string, log logger.StructuredLogger) (llmfactory.Config, error) {
	setting := func(key, fallback string) string {
		if value := strings.TrimSpace(getenv(key)); value != "" {
			return value
		}
		return fallback
	}
	timeout, err := time.ParseDuration(setting("LLM_TIMEOUT", env.DefaultLLMTimeout.String()))
	if err != nil {
		return llmfactory.Config{}, fmt.Errorf("LLM_TIMEOUT: %w", err)
	}
	return llmfactory.Config{
		Provider: setting("LLM_PROVIDER", llmfactory.ProviderOpenRouter), BaseURL: setting("LLM_BASE_URL", openrouter.DefaultBaseURL),
		APIKey: setting("LLM_API_KEY", ""), Model: setting("LLM_MODEL", openrouter.DefaultModel),
		ReasoningEffort: setting("LLM_REASONING_EFFORT", env.DefaultLLMReasoningEffort), Timeout: timeout, Logger: log,
	}, nil
}

type fallbackCount int

func (f *fallbackCount) SearchFallback() { *f++ }

func retriever(ctx context.Context, corpus *rules.Corpus, url string) (rules.Retriever, *fallbackCount, error) {
	count := new(fallbackCount)
	search := rules.Retriever{Text: rules.NewIndex(corpus.Passages)}
	if url == "" {
		return search, count, nil
	}
	vectors, err := rules.LoadVectors(corpus)
	if err != nil {
		return search, count, err
	}
	model := ollama.New(url, rules.EmbeddingModel, time.Minute)
	if _, err := model.Embed(ctx, rules.QuestionInput("warm up")); err != nil {
		return search, count, fmt.Errorf("load the embedding model: %w", err)
	}
	search.Vectors, search.Embed, search.Digest = vectors, model.Embed, model.Digest
	if found := search.Retrieve(ctx, "warm up", 1); found.Fallback != nil {
		return search, count, fmt.Errorf("the embedding search falls back to text: %w", found.Fallback)
	}
	search.Observer = count
	return search, count, nil
}
