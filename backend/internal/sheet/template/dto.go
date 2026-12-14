package template

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/plan"
)

type TemplateDTO struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	License      license.ID       `json:"license"`
	Kinds        []plan.SheetKind `json:"kinds,omitempty"`
	GameSystem   *GameSystemDTO   `json:"game_system,omitempty"`
	Fields       FieldGroupDTO    `json:"fields"`
	Default      bool             `json:"default"`
	SectionOrder []string         `json:"-"`
	Dice         *DiceDTO         `json:"dice,omitempty"`
	Actions      []ResetActionDTO `json:"actions,omitempty"`
}

type GameSystemDTO struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	CompatibilityLabel string              `json:"compatibility_label"`
	Notice             GameSystemNoticeDTO `json:"notice"`
}

type GameSystemNoticeDTO struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type ResetActionDTO struct {
	ID          string               `json:"id"`
	Label       string               `json:"label"`
	Assignments []ResetAssignmentDTO `json:"assignments"`
}

type ResetAssignmentDTO struct {
	Target     string `json:"target"`
	Expression string `json:"expression"`
	Filter     string `json:"filter,omitempty"`
}

type DiceDTO struct {
	Section map[string]string `json:"section,omitempty"`
	Row     map[string]string `json:"row,omitempty"`
	NotD20  *NotD20DTO        `json:"not_d20,omitempty"`
}

type NotD20DTO struct {
	Section []string `json:"section,omitempty"`
	Row     []string `json:"row,omitempty"`
}

type FieldGroupDTO map[string]FieldNodeDTO

type FieldNodeDTO struct {
	Schema   *FieldSchemaDTO `json:"schema,omitempty"`
	Children FieldGroupDTO   `json:"children,omitempty"`
	List     *ListDTO        `json:"list,omitempty"`
	Label    string          `json:"label,omitempty"`
	Columns  []string        `json:"columns,omitempty"`
	Order    []string        `json:"-"`
}

type ListDTO struct {
	Label    string        `json:"label"`
	Columns  []string      `json:"columns,omitempty"`
	Capacity int           `json:"capacity"`
	Shape    FieldGroupDTO `json:"shape"`
	Dice     string        `json:"dice,omitempty"`
	NotD20   bool          `json:"not_d20,omitempty"`
}

func (n FieldNodeDTO) MarshalJSON() ([]byte, error) {
	type payload struct {
		Schema   *FieldSchemaDTO `json:"schema,omitempty"`
		Children json.RawMessage `json:"children,omitempty"`
		List     json.RawMessage `json:"list,omitempty"`
		Label    string          `json:"label,omitempty"`
		Columns  []string        `json:"columns,omitempty"`
	}
	out := payload{Schema: n.Schema, Label: n.Label, Columns: n.Columns}
	if len(n.Children) > 0 {
		children, err := marshalFieldGroup(n.Children, n.Order)
		if err != nil {
			return nil, err
		}
		out.Children = children
	}
	if n.List != nil {
		list, err := n.List.marshalJSON()
		if err != nil {
			return nil, err
		}
		out.List = list
	}
	return json.Marshal(out)
}

func (l ListDTO) marshalJSON() (json.RawMessage, error) {
	shape, err := marshalFieldGroup(l.Shape, nil)
	if err != nil {
		return nil, err
	}
	type payload struct {
		Label    string          `json:"label"`
		Columns  []string        `json:"columns,omitempty"`
		Capacity int             `json:"capacity"`
		Shape    json.RawMessage `json:"shape"`
		Dice     string          `json:"dice,omitempty"`
		NotD20   bool            `json:"not_d20,omitempty"`
	}
	return json.Marshal(payload{
		Label:    l.Label,
		Columns:  l.Columns,
		Capacity: l.Capacity,
		Shape:    shape,
		Dice:     l.Dice,
		NotD20:   l.NotD20,
	})
}

type FieldSchemaDTO struct {
	Type             string           `json:"type"`
	Label            string           `json:"label"`
	Formula          string           `json:"formula,omitempty"`
	DependsOn        [][]string       `json:"depends_on,omitempty"`
	IsEditable       bool             `json:"is_editable"`
	Default          float64          `json:"default"`
	ExclusiveGroup   string           `json:"exclusive_group,omitempty"`
	OptionLabel      string           `json:"option_label,omitempty"`
	ColumnLabel      string           `json:"column_label,omitempty"`
	Generatable      bool             `json:"generatable,omitempty"`
	GeneratableKinds []plan.SheetKind `json:"generatable_kinds,omitempty"`
	PreferDefault    bool             `json:"prefer_default,omitempty"`
	Flag             bool             `json:"flag,omitempty"`
	Min              *float64         `json:"min,omitempty"`
	Max              *float64         `json:"max,omitempty"`
	Integer          bool             `json:"integer,omitempty"`
	Allowed          []float64        `json:"allowed,omitempty"`
	MaxLength        *int             `json:"max_length,omitempty"`
	Aggregate        *AggregateSchema `json:"aggregate,omitempty"`
}

func (t Template) ToDTO() TemplateDTO {
	return TemplateDTO{
		Dice:         diceToDTO(t),
		ID:           t.ID,
		Name:         t.Name,
		License:      license.Normalize(t.License),
		Kinds:        slices.Clone(t.Kinds),
		GameSystem:   gameSystemToDTO(t.GameSystemID),
		Fields:       t.Fields.toDTO(),
		Default:      t.Default,
		SectionOrder: slices.Clone(t.SectionOrder),
		Actions:      resetActionsToDTO(t.Actions),
	}
}

func resetActionsToDTO(actions []ResetAction) []ResetActionDTO {
	if len(actions) == 0 {
		return nil
	}
	dtos := make([]ResetActionDTO, len(actions))
	for i, action := range actions {
		assignments := make([]ResetAssignmentDTO, len(action.Assignments))
		for j, assignment := range action.Assignments {
			assignments[j] = ResetAssignmentDTO(assignment)
		}
		dtos[i] = ResetActionDTO{ID: action.ID, Label: action.Label, Assignments: assignments}
	}
	return dtos
}

func diceToDTO(t Template) *DiceDTO {
	notD20 := notD20ToDTO(t)
	if len(t.SectionDice) == 0 && len(t.RowDice) == 0 && notD20 == nil {
		return nil
	}
	return &DiceDTO{
		Section: maps.Clone(t.SectionDice),
		Row:     maps.Clone(t.RowDice),
		NotD20:  notD20,
	}
}

func notD20ToDTO(t Template) *NotD20DTO {
	if len(t.NotD20Sections) == 0 && len(t.NotD20Rows) == 0 {
		return nil
	}
	return &NotD20DTO{
		Section: slices.Clone(t.NotD20Sections),
		Row:     slices.Clone(t.NotD20Rows),
	}
}

func (d TemplateDTO) MarshalJSON() ([]byte, error) {
	type payload struct {
		ID         string           `json:"id"`
		Name       string           `json:"name"`
		License    license.ID       `json:"license"`
		Kinds      []plan.SheetKind `json:"kinds,omitempty"`
		GameSystem *GameSystemDTO   `json:"game_system,omitempty"`
		Fields     json.RawMessage  `json:"fields"`
		Default    bool             `json:"default"`
		Dice       *DiceDTO         `json:"dice,omitempty"`
		Actions    []ResetActionDTO `json:"actions,omitempty"`
	}
	fields, err := marshalFieldGroup(d.Fields, d.SectionOrder)
	if err != nil {
		return nil, err
	}
	return json.Marshal(payload{
		ID:         d.ID,
		Name:       d.Name,
		License:    license.Normalize(d.License),
		Kinds:      d.Kinds,
		GameSystem: d.GameSystem,
		Fields:     fields,
		Default:    d.Default,
		Dice:       d.Dice,
		Actions:    d.Actions,
	})
}

func marshalFieldGroup(group FieldGroupDTO, order []string) (json.RawMessage, error) {
	keys := make([]string, 0, len(group))
	emitted := make(map[string]bool, len(group))
	for _, key := range order {
		if _, ok := group[key]; ok && !emitted[key] {
			keys = append(keys, key)
			emitted[key] = true
		}
	}
	rest := make([]string, 0, len(group)-len(keys))
	for key := range group {
		if !emitted[key] {
			rest = append(rest, key)
		}
	}
	slices.Sort(rest)
	keys = append(keys, rest...)

	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		encodedKey, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		buf.Write(encodedKey)
		buf.WriteByte(':')
		encodedValue, err := json.Marshal(group[key])
		if err != nil {
			return nil, err
		}
		buf.Write(encodedValue)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func (g FieldGroup) toDTO() FieldGroupDTO {
	if len(g) == 0 {
		return FieldGroupDTO{}
	}

	dto := make(FieldGroupDTO, len(g))
	for name, node := range g {
		dto[name] = node.toDTO()
	}
	return dto
}

func (n FieldNode) toDTO() FieldNodeDTO {
	return FieldNodeDTO{
		Schema:   n.Schema.toDTO(),
		Children: n.Children.toDTO(),
		List:     n.List.toDTO(),
		Label:    n.Label,
		Columns:  slices.Clone(n.Columns),
		Order:    slices.Clone(n.Order),
	}
}

func (l *ListSchema) toDTO() *ListDTO {
	if l == nil {
		return nil
	}
	return &ListDTO{
		Label:    l.Label,
		Columns:  slices.Clone(l.Columns),
		Capacity: l.Capacity,
		Shape:    l.Shape.toDTO(),
		Dice:     l.Dice,
		NotD20:   l.NotD20,
	}
}

func (s *FieldSchema) toDTO() *FieldSchemaDTO {
	if s == nil {
		return nil
	}

	return &FieldSchemaDTO{
		Type:             s.Type,
		Label:            s.Label,
		Formula:          s.Formula,
		DependsOn:        cloneDependsOn(s.DependsOn),
		IsEditable:       s.IsEditable,
		Default:          s.Default,
		ExclusiveGroup:   s.ExclusiveGroup,
		OptionLabel:      s.OptionLabel,
		ColumnLabel:      s.ColumnLabel,
		Generatable:      s.Generatable,
		GeneratableKinds: slices.Clone(s.GeneratableKinds),
		PreferDefault:    s.PreferDefault,
		Flag:             s.Flag,
		Min:              clonePtr(s.Min),
		Max:              clonePtr(s.Max),
		Integer:          s.Integer,
		Allowed:          slices.Clone(s.Allowed),
		MaxLength:        clonePtr(s.MaxLength),
		Aggregate:        s.Aggregate.Clone(),
	}
}
