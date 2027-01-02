package eval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/llm"
	sharedjson "legnaris/backend/shared/json"
)

const (
	MaxCapUSD      = 1.00
	callReserveUSD = 0.01

	inputCeilingUSDPerMillion  = 1.0
	outputCeilingUSDPerMillion = 4.0
)

var ErrSpendCap = errors.New("spend cap reached")

type Job struct {
	Cost, Reserved                   float64
	Tokens                           int
	Unpriced                         bool
	Raw, RawBad, Unreadable, Refused int
	Cited, BadCited                  int
}

type Meter struct {
	client     llm.Client
	ledger     *os.File
	cap, spent float64
	overBilled bool
	job        Job
}

func NewMeter(client llm.Client, ledger string, capUSD float64) (*Meter, error) {
	if !(capUSD > 0 && capUSD <= MaxCapUSD) {
		return nil, fmt.Errorf("the spend cap must be above 0 and at most %.2f", MaxCapUSD)
	}
	file, err := os.OpenFile(ledger, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open cost ledger: %w", err)
	}
	spent, err := lockAndSum(file)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("cost ledger %s: %w", ledger, err), file.Close())
	}
	return &Meter{client: client, ledger: file, cap: capUSD, spent: spent}, nil
}

func lockAndSum(file *os.File) (float64, error) {
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return 0, fmt.Errorf("another run holds it: %w", err)
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		return 0, err
	}
	total := 0.0
	for _, line := range strings.Fields(string(raw)) {
		amount, err := strconv.ParseFloat(line, 64)
		if err != nil || !(amount >= -MaxCapUSD && amount <= MaxCapUSD) {
			return 0, fmt.Errorf("invalid line %q", line)
		}
		total += amount
	}
	return total, nil
}

func (m *Meter) Close() error { return m.ledger.Close() }

func (m *Meter) TakeJob() Job {
	job := m.job
	m.job = Job{}
	return job
}

func (m *Meter) Spent() float64 { return m.spent }

func (m *Meter) book(amount float64) error {
	if _, err := fmt.Fprintln(m.ledger, strconv.FormatFloat(amount, 'f', -1, 64)); err != nil {
		m.spent = m.cap
		return fmt.Errorf("write cost ledger: %w", err)
	}
	m.spent += amount
	return nil
}

func (m *Meter) Generate(ctx context.Context, req llm.Request) (llm.Response, error) {
	encoded, err := json.Marshal(req)
	if err != nil {
		return llm.Response{}, fmt.Errorf("size the request: %w", err)
	}
	bound := (float64(len(encoded))*inputCeilingUSDPerMillion + float64(req.MaxTokens)*outputCeilingUSDPerMillion) / 1e6
	reserve := max(bound, callReserveUSD)
	if m.overBilled || m.spent+reserve > m.cap {
		return llm.Response{}, ErrSpendCap
	}
	if err := m.book(reserve); err != nil {
		return llm.Response{}, err
	}
	response, err := m.client.Generate(ctx, req)
	cost, priced := response.Usage.Cost()
	if !priced {
		cost, m.job.Unpriced = reserve, true
		m.job.Reserved += reserve
	}
	m.overBilled = cost > reserve
	if last := len(req.Messages) - 1; last >= 0 && strings.HasPrefix(req.Messages[last].Content, assistant.RepairPrefix) {
		m.job.Refused++
	}
	m.job.Cost += cost
	m.job.Tokens += response.Usage.TotalTokens
	if bookErr := m.book(cost - reserve); bookErr != nil {
		return response, bookErr
	}
	switch {
	case errors.Is(err, llm.ErrInvalidOutput) || (err != nil && response.Usage.CompletionTokens > 0):
		m.job.Unreadable++
	case err == nil && (len(response.ToolCalls) == 0 || len(req.Tools) == 0):
		m.inspect(req, response.Output)
	}
	return response, err
}

func offeredIDs(messages []llm.Message) map[string][]string {
	offered := map[string][]string{}
	for _, message := range messages {
		start := strings.Index(message.Content, "{")
		var seen struct {
			Choices []levelup.Choice `json:"choices"`
			Plan    struct {
				Choices []levelup.Choice `json:"choices"`
			} `json:"plan"`
		}
		if message.Role == "assistant" || start < 0 || sharedjson.DecodeBytes([]byte(message.Content[start:]), &seen) != nil {
			continue
		}
		for _, choice := range slices.Concat(seen.Choices, seen.Plan.Choices) {
			for _, option := range choice.Options {
				offered[choice.ID] = append(offered[choice.ID], option.ID)
			}
		}
	}
	return offered
}

func (m *Meter) inspect(req llm.Request, output []byte) {
	var given struct {
		Choices []struct {
			ChoiceID  string             `json:"choice_id"`
			Suggested []string           `json:"suggested"`
			Options   []assistant.Reason `json:"options"`
		} `json:"choices"`
	}
	if sharedjson.DecodeBytesStrict(output, &given) != nil {
		m.job.Unreadable++
		return
	}
	offered := offeredIDs(req.Messages)
	var searched strings.Builder
	for _, message := range req.Messages {
		if message.Role == "tool" {
			searched.WriteString(message.Content)
		}
	}
	for _, choice := range given.Choices {
		ids := slices.Clone(choice.Suggested)
		for _, reason := range choice.Options {
			ids = append(ids, reason.OptionID)
			if reason.PassageID == "" {
				continue
			}
			m.job.Cited++
			if !strings.Contains(searched.String(), strconv.Quote(reason.PassageID)) {
				m.job.BadCited++
			}
		}
		slices.Sort(ids)
		for _, id := range slices.Compact(ids) {
			m.job.Raw++
			if !slices.Contains(offered[choice.ChoiceID], id) {
				m.job.RawBad++
			}
		}
	}
}
