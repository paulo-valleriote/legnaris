package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llm/openrouter"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/env"
	sharedjson "legnaris/backend/shared/json"
	"legnaris/backend/shared/logger"
)

const (
	defaultMaxCostUSD = 1.00
	defaultLedgerName = "legnaris-generation-eval-cost.jsonl"
	defaultEvalKind   = plan.KindCharacter
	localModelAlias   = "legnaris-local"
)

type clientFactory func(openrouter.Config) (llm.Client, error)

type evalInfo struct {
	TemplateID     string `json:"template_id"`
	Kind           string `json:"kind"`
	Model          string `json:"model"`
	PromptVersion  string `json:"prompt_version"`
	CatalogVersion string `json:"catalog_version"`
	Tools          bool   `json:"tools,omitempty"`
	LocalModel     bool   `json:"local_model,omitempty"`
}

type evalMode struct {
	tools bool
	local bool
}

type costEntry struct {
	Model         string   `json:"model"`
	PromptVersion string   `json:"prompt_version"`
	CostUSD       *float64 `json:"cost_usd,omitempty"`
	Known         bool     `json:"known"`
	At            string   `json:"at"`
}

type traceEntry struct {
	Commit               string         `json:"commit"`
	Seed                 int64          `json:"seed,omitempty"`
	PromptVersion        string         `json:"prompt_version"`
	CatalogVersion       string         `json:"catalog_version"`
	Model                string         `json:"model"`
	TemplateID           string         `json:"template_id"`
	Kind                 string         `json:"kind"`
	Concept              string         `json:"concept"`
	Attempt              int            `json:"attempt"`
	Class                string         `json:"class,omitempty"`
	InitiativeSource     string         `json:"initiative_source,omitempty"`
	ClassSource          string         `json:"class_source,omitempty"`
	Status               string         `json:"status"`
	MechanicalViolations *int           `json:"mechanical_violations,omitempty"`
	DeliveredViolations  *int           `json:"delivered_violations,omitempty"`
	DeliveredProblems    []string       `json:"delivered_problems,omitempty"`
	RawOutput            string         `json:"raw_output,omitempty"`
	AssembledSheet       map[string]any `json:"assembled_sheet,omitempty"`
	Error                string         `json:"error,omitempty"`
	FinishReason         string         `json:"finish_reason,omitempty"`
	Provider             string         `json:"provider,omitempty"`
	PromptTokens         int            `json:"prompt_tokens,omitempty"`
	CompletionTokens     int            `json:"completion_tokens,omitempty"`
	ReasoningTokens      int            `json:"reasoning_tokens,omitempty"`
	CostUSD              *float64       `json:"cost_usd,omitempty"`
	ToolCalls            []string       `json:"tool_calls,omitempty"`
	LatencyMS            int64          `json:"latency_ms"`
	At                   string         `json:"at"`
}

type discardLogger struct{}

func (discardLogger) Info(context.Context, string, ...logger.Attribute) {}

func (discardLogger) Debug(context.Context, string, ...logger.Attribute) {}

func (discardLogger) Warn(context.Context, string, ...logger.Attribute) {}

func (discardLogger) Error(context.Context, string, ...logger.Attribute) {}

func (discardLogger) Fatal(context.Context, string, ...logger.Attribute) {}

func (l discardLogger) With(string, string) logger.StructuredLogger {
	return l
}

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr, func(cfg openrouter.Config) (llm.Client, error) {
		return openrouter.New(cfg)
	}))
}

//nolint:gocyclo
func run(args []string, getenv func(string) string, stdout, stderr io.Writer, newClient clientFactory) int {
	flags := flag.NewFlagSet("geneval", flag.ContinueOnError)
	flags.SetOutput(stderr)
	infoOnly := flags.Bool("info", false, "print the prompt version, model and template without calling the provider")
	templateID := flags.String("template", "", "template id; empty uses the default template")
	kindFlag := flags.String("kind", string(defaultEvalKind), "sheet kind")
	seedFlag := flags.Int64("seed", 0, "spell crop seed; 0 picks a random generation seed")
	partyLevelFlag := flags.Int("party-level", 0, "party level 1 to 20 for an npc or enemy stat block; 0 leaves it unset")
	threatFlag := flags.String("threat", "", "threat civilian, standard, strong or legendary for an npc or enemy stat block; empty leaves it unset")
	layersFlag := flags.Bool("layers", false, "print the estimated prompt tokens per layer for each sheet kind, without calling the provider")
	traceSummaryFlag := flags.Bool("trace-summary", false, "summarize provider calls per generation from the trace files given as arguments")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *layersFlag {
		return printLayers(stdout, stderr)
	}
	if *traceSummaryFlag {
		return printTraceSummary(flags.Args(), stdout, stderr)
	}

	kind := plan.SheetKind(strings.TrimSpace(*kindFlag))
	tmpl, dag, err := loadTemplate(*templateID)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	if !tmpl.AcceptsKind(kind) {
		_, _ = fmt.Fprintf(stderr, "geneval: template %q does not accept kind %q\n", tmpl.ID, kind)
		return 1
	}
	system, err := generation.SystemPrompt(tmpl, kind)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	version := generation.PromptVersion(system)
	characterBuild := kind == plan.KindCharacter && strings.TrimSpace(getenv("EVAL_CHARACTER_BUILD")) == "1"
	if characterBuild {
		version = generation.CharacterBuildPromptVersion(tmpl.ID)
	}
	model := modelFromEnvironment(getenv)
	mode := evalMode{
		tools: characterBuild && strings.TrimSpace(getenv("EVAL_GENERATION_TOOLS")) == "1",
		local: localModel(getenv("LLM_BASE_URL"), model),
	}
	version = generation.ToolsPromptVersion(version, mode.tools)

	if *infoOnly {
		encoded, err := json.Marshal(evalInfo{
			TemplateID:     tmpl.ID,
			Kind:           string(kind),
			Model:          model,
			PromptVersion:  version,
			CatalogVersion: catalog.Version,
			Tools:          mode.tools,
			LocalModel:     mode.local,
		})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "geneval:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(encoded))
		return 0
	}

	concept := strings.TrimSpace(flags.Arg(0))
	if concept == "" {
		_, _ = fmt.Fprintln(stderr, "geneval: a concept is required")
		return 2
	}
	var partyLevel *int
	if *partyLevelFlag != 0 {
		if *partyLevelFlag < generation.MinPartyLevel || *partyLevelFlag > generation.MaxPartyLevel {
			_, _ = fmt.Fprintf(stderr, "geneval: -party-level must be between %d and %d\n", generation.MinPartyLevel, generation.MaxPartyLevel)
			return 2
		}
		level := *partyLevelFlag
		partyLevel = &level
	}
	threat := strings.TrimSpace(*threatFlag)
	if threat != "" && !generation.ValidStatBlockThreat(threat) {
		_, _ = fmt.Fprintln(stderr, "geneval: -threat must be civilian, standard, strong or legendary")
		return 2
	}
	seed := *seedFlag
	if seed == 0 {
		seed = generation.RandomSeed()
	}

	ledgerPath := strings.TrimSpace(getenv("EVAL_COST_LEDGER"))
	if ledgerPath == "" {
		ledgerPath = filepath.Join(os.TempDir(), defaultLedgerName)
	}
	maxCost, err := maxCostFromEnvironment(getenv)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	cfg, err := clientConfig(getenv, model)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	client, err := newClient(cfg)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}

	tracePath := strings.TrimSpace(getenv("EVAL_TRACE_PATH"))
	commit := strings.TrimSpace(getenv("EVAL_COMMIT"))
	if commit == "" {
		commit = "unknown"
	}
	var values map[string]any
	if characterBuild {
		values, err = draftCharacter(context.Background(), client, tmpl, dag, concept, seed, ledgerPath, version, model, maxCost, tracePath, commit, mode)
	} else {
		values, err = draft(context.Background(), client, tmpl, dag, kind, concept, seed, partyLevel, threat, ledgerPath, version, model, maxCost, tracePath, commit, mode)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval:", err)
		return 1
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "geneval: encode sheet:", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, string(encoded))
	return 0
}

func loadDefaultTemplate() (*template.Template, *template.DAG, error) {
	return loadTemplate("")
}

func loadTemplate(id string) (*template.Template, *template.DAG, error) {
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	if err != nil {
		return nil, nil, fmt.Errorf("build template registry: %w", err)
	}
	if id == "" {
		for _, tmpl := range template.DefaultTemplates() {
			if tmpl.Default {
				id = tmpl.ID
				break
			}
		}
	}
	if id == "" {
		return nil, nil, errors.New("no default template")
	}
	tmpl, ok := registry.FetchByID(id)
	if !ok {
		return nil, nil, fmt.Errorf("template %q is not in the registry", id)
	}
	dag, ok := registry.DAG(id)
	if !ok {
		return nil, nil, fmt.Errorf("template %q has no DAG", id)
	}
	return tmpl, dag, nil
}

func modelFromEnvironment(getenv func(string) string) string {
	if value := strings.TrimSpace(getenv("LLM_MODEL")); value != "" {
		return value
	}
	return openrouter.DefaultModel
}

func clientConfig(getenv func(string) string, model string) (openrouter.Config, error) {
	provider := strings.TrimSpace(getenv("LLM_PROVIDER"))
	if provider != "" && provider != "openrouter" {
		return openrouter.Config{}, fmt.Errorf("LLM_PROVIDER %q is not supported", provider)
	}
	baseURL := strings.TrimSpace(getenv("LLM_BASE_URL"))
	if baseURL == "" {
		baseURL = openrouter.DefaultBaseURL
	}
	timeout := env.DefaultLLMTimeout
	if value := strings.TrimSpace(getenv("LLM_TIMEOUT")); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return openrouter.Config{}, fmt.Errorf("LLM_TIMEOUT: %w", err)
		}
		timeout = parsed
	}
	return openrouter.Config{
		BaseURL:         baseURL,
		APIKey:          strings.TrimSpace(getenv("LLM_API_KEY")),
		Model:           model,
		ReasoningEffort: strings.TrimSpace(getenv("LLM_REASONING_EFFORT")),
		Timeout:         timeout,
		Logger:          discardLogger{},
	}, nil
}

func localModel(baseURL, model string) bool {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || model != localModelAlias {
		return false
	}
	ip := net.ParseIP(parsed.Hostname())
	return parsed.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
}

func maxCostFromEnvironment(getenv func(string) string) (float64, error) {
	value := strings.TrimSpace(getenv("EVAL_MAX_COST_USD"))
	if value == "" {
		return defaultMaxCostUSD, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || parsed <= 0 || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("EVAL_MAX_COST_USD %q must be a positive number", value)
	}
	return parsed, nil
}

const (
	MaxTransientRetries = 1

	traceStatusSuccess   = "success"
	traceStatusRepair    = "repair"
	traceStatusRetry     = "retry"
	traceStatusFailed    = "failed"
	traceStatusError     = "error"
	traceStatusToolRound = "tool_round"
)

func draft(ctx context.Context, client llm.Client, tmpl *template.Template, dag *template.DAG, kind plan.SheetKind, concept string, seed int64, partyLevel *int, threat string, ledgerPath, promptVersion, model string, maxCost float64, tracePath, commit string, mode evalMode) (map[string]any, error) {
	system, err := generation.SystemPrompt(tmpl, kind)
	if err != nil {
		return nil, err
	}
	schema, err := generation.OutputSchema(tmpl, kind)
	if err != nil {
		return nil, err
	}
	evalDraft := newEvalDraft(client, ledgerPath, promptVersion, model, maxCost, tracePath, mode.local, traceEntry{
		Commit: commit, Seed: seed, PromptVersion: promptVersion, CatalogVersion: catalog.Version,
		Model: model, TemplateID: tmpl.ID, Kind: string(kind), Concept: concept,
	})
	selection, err := generation.StatBlockSelection(tmpl, concept, seed, partyLevel, threat)
	if err != nil {
		return nil, err
	}
	result, err := generation.DraftSheet(ctx, generation.SheetInput{
		Kind:      kind,
		Concept:   concept,
		Selection: selection,
		System:    system,
		Schema:    schema,
		Parse: func(output []byte) (map[string]any, error) {
			values, retry, err := buildValues(tmpl, dag, kind, concept, output, selection)
			if err != nil && retry {
				var outputErr *generation.OutputError
				if !errors.As(err, &outputErr) {
					return nil, &generation.OutputError{Problems: []string{err.Error()}}
				}
			}
			return values, err
		},
		Call:   evalDraft.call,
		Budget: generation.NewCallBudget(),
		Report: evalDraft.record,
	})
	if err := evalDraft.check(err); err != nil {
		return nil, err
	}
	return result.Values, nil
}

func generateWithRetry(ctx context.Context, client llm.Client, req llm.Request, ledgerPath, promptVersion, model string, maxCost float64, tracePath string, local bool, attempt int, entry *traceEntry, budget *generation.CallBudget) (llm.Response, error) {
	for transient := 0; ; transient++ {
		if err := spendAllowed(ledgerPath, maxCost, local); err != nil {
			return llm.Response{}, traceError(tracePath, *entry, err)
		}
		budget.Spend()
		entry.CostUSD = nil
		entry.RawOutput = ""
		entry.Error = ""
		startedAt := time.Now()
		resp, err := client.Generate(ctx, req)
		entry.Attempt = attempt*(MaxTransientRetries+1) + transient + 1
		entry.LatencyMS = time.Since(startedAt).Milliseconds()
		entry.At = time.Now().UTC().Format(time.RFC3339)
		recordResponseMeta(entry, resp)
		if err == nil {
			if costErr := recordAttemptCost(ledgerPath, promptVersion, model, maxCost, local, resp, entry); costErr != nil {
				return resp, traceError(tracePath, *entry, costErr)
			}
			entry.Error = ""
			return resp, nil
		}
		_, known := resp.Usage.Cost()
		if costErr := recordAttemptCost(ledgerPath, promptVersion, model, maxCost, local, resp, entry); costErr != nil {
			return resp, traceError(tracePath, *entry, fmt.Errorf("%w; %w", err, costErr))
		}
		if errors.Is(err, llm.ErrInvalidOutput) {
			entry.Error = ""
			return resp, nil
		}
		if errors.Is(err, llm.ErrTransient) && (known || local) && transient < MaxTransientRetries && !budget.Exhausted() {
			entry.Status = traceStatusRetry
			entry.Error = err.Error()
			if traceErr := recordTrace(tracePath, *entry); traceErr != nil {
				return resp, traceErr
			}
			continue
		}
		return resp, traceError(tracePath, *entry, err)
	}
}

func recordResponseMeta(entry *traceEntry, resp llm.Response) {
	if resp.Model != "" {
		entry.Model = resp.Model
	}
	entry.FinishReason = resp.FinishReason
	entry.Provider = resp.Provider
	entry.PromptTokens = resp.Usage.PromptTokens
	entry.CompletionTokens = resp.Usage.CompletionTokens
	entry.ReasoningTokens = resp.Usage.ReasoningTokens
}

func recordAttemptCost(ledgerPath, promptVersion, model string, maxCost float64, local bool, resp llm.Response, entry *traceEntry) error {
	cost, known := resp.Usage.Cost()
	responseModel := resp.Model
	if responseModel == "" {
		responseModel = model
	}
	entry.Model = responseModel
	entry.RawOutput = string(resp.Output)
	entry.CostUSD = costPointer(cost, known)
	if err := recordCost(ledgerPath, costEntry{
		Model:         responseModel,
		PromptVersion: promptVersion,
		CostUSD:       costPointer(cost, known),
		Known:         known,
		At:            time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}
	if !known && !local {
		return block(ledgerPath, fmt.Sprintf("cost is unknown for model %s", responseModel))
	}
	total, _, err := ledgerTotal(ledgerPath)
	if err != nil {
		return err
	}
	if total > maxCost {
		return block(ledgerPath, fmt.Sprintf("cost cap %.4f USD exceeded by total %.4f USD", maxCost, total))
	}
	return nil
}

//nolint:gocyclo
func draftCharacter(ctx context.Context, client llm.Client, tmpl *template.Template, dag *template.DAG, concept string, seed int64, ledgerPath, ledgerVersion, model string, maxCost float64, tracePath, commit string, mode evalMode) (map[string]any, error) {
	selection := generation.ReadSelection(concept, 0)
	selection.Seed = seed
	schema, err := generation.CharacterBuildSchema(selection)
	if err != nil {
		return nil, err
	}
	var evalDraft *evalDraft
	system, tools, err := generation.OfferCharacterTools(mode.tools, generation.CharacterBuildPrompt(selection), selection, tmpl, dag,
		func(round generation.ToolRound) { evalDraft.observe(round) })
	if err != nil {
		return nil, err
	}
	version := generation.ToolsPromptVersion(generation.PromptVersion(system), mode.tools)
	evalDraft = newEvalDraft(client, ledgerPath, ledgerVersion, model, maxCost, tracePath, mode.local, traceEntry{
		Commit: commit, Seed: seed, PromptVersion: version, CatalogVersion: catalog.Version,
		Model: model, TemplateID: tmpl.ID, Kind: string(plan.KindCharacter), Concept: concept,
		Class: selection.Class, ClassSource: selection.ClassSource,
	})
	result, err := generation.DraftCharacter(ctx, generation.CharacterInput{
		Concept:   concept,
		Selection: selection,
		System:    system,
		Schema:    schema,
		Template:  tmpl,
		DAG:       dag,
		Call:      evalDraft.call,
		Tools:     tools,
		Budget:    generation.NewCharacterBudget(mode.tools),
		Report:    evalDraft.record,
	})
	if err := evalDraft.check(err); err != nil {
		return nil, err
	}
	return result.Values, nil
}

type evalDraft struct {
	client        llm.Client
	ledgerPath    string
	promptVersion string
	model         string
	maxCost       float64
	tracePath     string
	local         bool
	base          traceEntry
	current       traceEntry
	pending       bool
	err           error
}

func newEvalDraft(client llm.Client, ledgerPath, promptVersion, model string, maxCost float64, tracePath string, local bool, base traceEntry) *evalDraft {
	base.At = time.Now().UTC().Format(time.RFC3339)
	return &evalDraft{
		client:        client,
		ledgerPath:    ledgerPath,
		promptVersion: promptVersion,
		model:         model,
		maxCost:       maxCost,
		tracePath:     tracePath,
		local:         local,
		base:          base,
	}
}

func (d *evalDraft) call(ctx context.Context, attempt int, req llm.Request, budget *generation.CallBudget) (llm.Response, error) {
	d.flushToolRound()
	if d.err != nil {
		return llm.Response{}, d.err
	}
	if err := spendAllowed(d.ledgerPath, d.maxCost, d.local); err != nil {
		return llm.Response{}, err
	}
	d.current = d.base
	d.current.Attempt = attempt + 1
	resp, err := generateWithRetry(ctx, d.client, req, d.ledgerPath, d.promptVersion, d.model, d.maxCost, d.tracePath, d.local, attempt, &d.current, budget)
	d.pending = err == nil && len(resp.ToolCalls) > 0
	return resp, err
}

func (d *evalDraft) observe(round generation.ToolRound) {
	name := round.Name
	if round.Code != "" {
		name += ":" + round.Code
	}
	d.current.ToolCalls = append(d.current.ToolCalls, name)
}

func (d *evalDraft) flushToolRound() {
	if !d.pending || d.err != nil {
		return
	}
	d.pending = false
	entry := d.current
	entry.Status = traceStatusToolRound
	entry.RawOutput = ""
	d.err = recordTrace(d.tracePath, entry)
}

func (d *evalDraft) record(attempt generation.Attempt) {
	if d.err != nil {
		return
	}
	d.pending = false
	entry := d.current
	entry.At = time.Now().UTC().Format(time.RFC3339)
	switch attempt.Outcome {
	case generation.AttemptAccepted, generation.AttemptCorrected:
		entry.Status = traceStatusSuccess
		entry.Error = ""
		violations := attempt.Violations
		if attempt.Kind == plan.KindCharacter {
			entry.MechanicalViolations = &violations
		}
		entry.AssembledSheet = attempt.Values
		recordDeliveredProblems(&entry, attempt.Kind, attempt.Values)
	case generation.AttemptRepair:
		entry.Status = traceStatusRepair
		entry.Error = attempt.Err.Error()
	case generation.AttemptFailed:
		entry.Status = traceStatusFailed
		entry.Error = attempt.Err.Error()
	case generation.AttemptRejected:
		return
	}
	d.err = recordTrace(d.tracePath, entry)
}

func (d *evalDraft) check(loopErr error) error {
	d.flushToolRound()
	if d.err != nil {
		return d.err
	}
	if loopErr == nil {
		return nil
	}
	var rejected *generation.OutputRejectedError
	if errors.As(loopErr, &rejected) {
		entry := d.base
		entry.Attempt = generation.MaxSchemaRetries + 1
		entry.Status = traceStatusFailed
		entry.Error = loopErr.Error()
		entry.At = time.Now().UTC().Format(time.RFC3339)
		if err := recordTrace(d.tracePath, entry); err != nil {
			return err
		}
	}
	return loopErr
}

func recordDeliveredProblems(entry *traceEntry, kind plan.SheetKind, assembled map[string]any) {
	if kind == plan.KindNPC || kind == plan.KindEnemy {
		entry.InitiativeSource = generation.StatBlockInitiativeSource(assembled)
	}
	issues := generation.DeliveredSheetViolations(kind, assembled)
	count := len(issues)
	entry.DeliveredViolations = &count
	if len(issues) > 5 {
		issues = issues[:5]
	}
	entry.DeliveredProblems = issues
}

func buildValues(tmpl *template.Template, dag *template.DAG, kind plan.SheetKind, concept string, output []byte, selection generation.Selection) (map[string]any, bool, error) {
	object, err := generation.ParseOutput(output)
	if err != nil {
		return nil, true, err
	}
	expanded, err := generation.Expand(tmpl, kind, object)
	if err != nil {
		return nil, true, err
	}
	values, err := generation.AssembleSelected(tmpl, dag, kind, expanded, selection)
	if err != nil {
		return nil, false, err
	}
	values, err = template.NormalizeGenerated(tmpl, dag, kind, concept, values)
	if err != nil {
		return nil, false, err
	}
	return values, false, nil
}

func traceError(path string, entry traceEntry, cause error) error {
	entry.Status = traceStatusError
	entry.Error = cause.Error()
	if err := recordTrace(path, entry); err != nil {
		return err
	}
	return cause
}

func costPointer(cost float64, known bool) *float64 {
	if !known {
		return nil
	}
	return &cost
}

func spendAllowed(ledgerPath string, maxCost float64, local bool) error {
	if reason, blocked := readBlocked(ledgerPath); blocked {
		return fmt.Errorf("eval aborted: %s", reason)
	}
	total, unknown, err := ledgerTotal(ledgerPath)
	if err != nil {
		return err
	}
	if unknown && !local {
		return block(ledgerPath, "cost is unknown in the ledger")
	}
	if total >= maxCost {
		return block(ledgerPath, fmt.Sprintf("cost cap reached at %.4f USD", total))
	}
	return nil
}

func ledgerTotal(path string) (float64, bool, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("open cost ledger: %w", err)
	}
	defer func() { _ = file.Close() }()

	total := 0.0
	unknown := false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry costEntry
		if err := sharedjson.DecodeBytes([]byte(line), &entry); err != nil {
			return 0, false, fmt.Errorf("read cost ledger: %w", err)
		}
		if !entry.Known || entry.CostUSD == nil {
			unknown = true
			continue
		}
		total += *entry.CostUSD
	}
	if err := scanner.Err(); err != nil {
		return 0, false, fmt.Errorf("read cost ledger: %w", err)
	}
	return total, unknown, nil
}

func recordCost(path string, entry costEntry) error {
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode cost entry: %w", err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open cost ledger: %w", err)
	}
	_, writeErr := file.Write(append(encoded, '\n'))
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write cost ledger: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close cost ledger: %w", closeErr)
	}
	return nil
}

func recordTrace(path string, entry traceEntry) error {
	if path == "" {
		return nil
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode eval trace: %w", err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open eval trace: %w", err)
	}
	_, writeErr := file.Write(append(encoded, '\n'))
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write eval trace: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close eval trace: %w", closeErr)
	}
	return nil
}

func block(ledgerPath, reason string) error {
	if err := os.WriteFile(ledgerPath+".blocked", []byte(reason+"\n"), 0o600); err != nil {
		return fmt.Errorf("write eval block: %w", err)
	}
	return fmt.Errorf("eval aborted: %s", reason)
}

func readBlocked(ledgerPath string) (string, bool) {
	data, err := os.ReadFile(ledgerPath + ".blocked")
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(data)), true
}
