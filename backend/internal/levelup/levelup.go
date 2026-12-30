package levelup

import (
	"errors"
	"fmt"
	"slices"

	"legnaris/backend/internal/sheet/catalog"
)

const (
	TemplateID = "fifth_character_v1"
	MaxLevel   = 20
)

var (
	ErrUnsupportedSheet = errors.New("level up supports the 5E Character only")
	ErrInvalidLevel     = errors.New("sheet level is not a whole number from 1 to 20")
	ErrMaxLevel         = errors.New("character is at the maximum level")
	ErrMulticlass       = errors.New("multiclass sheets are not supported")
	ErrUnknownClass     = errors.New("class is not in the content catalog")
	ErrIllegalOption    = errors.New("option is not legal for this choice")
	ErrAlreadyOnSheet   = errors.New("option is already on the sheet")
	ErrIncompletePlan   = errors.New("a choice is missing picks")
)

type Picks map[string][]string

type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Choice struct {
	ID      string   `json:"id"`
	Count   int      `json:"count"`
	Repeat  bool     `json:"repeat,omitempty"`
	Options []Option `json:"options"`
}

type Gain struct {
	Kind  string `json:"kind"`
	Name  string `json:"name,omitempty"`
	From  int    `json:"from,omitempty"`
	To    int    `json:"to,omitempty"`
	Value string `json:"value,omitempty"`
}

type Plan struct {
	Class       string         `json:"class"`
	From        int            `json:"from"`
	To          int            `json:"to"`
	Gains       []Gain         `json:"gains"`
	Choices     []Choice       `json:"choices"`
	Manual      []string       `json:"manual,omitempty"`
	Unsupported []string       `json:"unsupported,omitempty"`
	Changes     map[string]any `json:"changes"`
	picks       Picks
}

func (p Plan) Complete() error {
	for _, choice := range p.Choices {
		if len(p.picks[choice.ID]) != choice.Count {
			return fmt.Errorf("%w: %s", ErrIncompletePlan, choice.ID)
		}
	}
	return nil
}

type builder struct {
	sheet       state
	class       catalog.Class
	subclass    catalog.Subclass
	species     catalog.Species
	row, before catalog.ClassLevel
	picks       Picks
	used        map[string]bool
	plan        Plan
	err         error
}

func For(templateID string, data map[string]any, picks Picks) (Plan, error) {
	if templateID != TemplateID {
		return Plan{}, ErrUnsupportedSheet
	}
	b, err := newBuilder(data, picks)
	if err != nil {
		return Plan{}, err
	}
	scores := b.sheet.copyScores()
	b.chooseSubclass()
	b.set(b.plan.To, "identity", "level")
	b.chooseFeat()
	b.classFeatures()
	b.subclassFeatures()
	b.speciesGains()
	b.classSpells()
	b.invocations()
	b.weaponMastery()
	b.numbers(scores)
	for _, id := range sortedKeys(picks) {
		if !b.used[id] {
			b.fail(fmt.Errorf("%w: no such choice", ErrIllegalOption))
		}
	}
	if b.err != nil {
		return Plan{}, b.err
	}
	return b.plan, nil
}

func newBuilder(data map[string]any, picks Picks) (*builder, error) {
	sheet := readState(data)
	level, ok := sheet.level()
	switch {
	case !ok || level < 1 || level > MaxLevel:
		return nil, ErrInvalidLevel
	case level == MaxLevel:
		return nil, ErrMaxLevel
	case sheet.multiclass():
		return nil, ErrMulticlass
	}
	class, ok := findClass(sheet.text("identity", "class"))
	if !ok {
		return nil, ErrUnknownClass
	}
	row, _ := class.AtLevel(level + 1)
	before, _ := class.AtLevel(level)
	b := &builder{
		sheet: sheet, class: class, row: row, before: before, picks: picks, used: map[string]bool{},
		plan: Plan{
			Class: class.Name, From: level, To: level + 1, picks: picks,
			Gains: []Gain{}, Choices: []Choice{}, Changes: map[string]any{},
		},
	}
	species, ok := findSpecies(sheet.text("identity", "species"))
	if !ok {
		b.plan.Unsupported = append(b.plan.Unsupported, "species")
	}
	b.species = species
	return b, nil
}

func (b *builder) fail(err error) {
	if b.err == nil {
		b.err = err
	}
}

func (b *builder) choose(id string, count int, repeat bool, options []Option, held func(Option) bool) []string {
	open := make([]Option, 0, len(options))
	taken := map[string]bool{}
	for _, option := range options {
		if held != nil && held(option) {
			taken[option.ID] = true
			continue
		}
		open = append(open, option)
	}
	if !repeat {
		count = min(count, len(open))
	}
	if count <= 0 || len(open) == 0 {
		return nil
	}
	b.plan.Choices = append(b.plan.Choices, Choice{ID: id, Count: count, Repeat: repeat, Options: open})
	b.used[id] = true
	picked := b.picks[id]
	if len(picked) > count {
		b.fail(fmt.Errorf("%w: too many picks for %s", ErrIllegalOption, id))
		return nil
	}
	seen := map[string]bool{}
	for _, pick := range picked {
		legal := slices.ContainsFunc(open, func(option Option) bool { return option.ID == pick })
		switch {
		case !legal && taken[pick]:
			b.fail(fmt.Errorf("%w: %s", ErrAlreadyOnSheet, id))
			return nil
		case !legal || (seen[pick] && !repeat):
			b.fail(fmt.Errorf("%w: %s", ErrIllegalOption, id))
			return nil
		}
		seen[pick] = true
	}
	return picked
}

func (b *builder) set(value any, path ...string) {
	node := b.plan.Changes
	for _, key := range path[:len(path)-1] {
		child, ok := node[key].(map[string]any)
		if !ok {
			child = map[string]any{}
			node[key] = child
		}
		node = child
	}
	node[path[len(path)-1]] = value
}

func (b *builder) gain(kind, name string, from, to int) {
	b.plan.Gains = append(b.plan.Gains, Gain{Kind: kind, Name: name, From: from, To: to})
}
