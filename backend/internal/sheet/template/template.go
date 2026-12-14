package template

import (
	"slices"
	"time"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/plan"
)

func (t *Template) AcceptsKind(kind plan.SheetKind) bool {
	return kind != "" && slices.Contains(t.Kinds, kind)
}

func (t *Template) GuidanceFor(kind plan.SheetKind) string {
	if guidance := t.PromptGuidanceByKind[kind]; guidance != "" {
		return guidance
	}
	return t.PromptGuidance
}

type FieldGroup map[string]FieldNode

type FieldNode struct {
	Schema   *FieldSchema `bson:"schema"`
	Children FieldGroup   `bson:"children"`
	List     *ListSchema  `bson:"list,omitempty"`
	Label    string       `bson:"label,omitempty"`
	Columns  []string     `bson:"columns,omitempty"`
	Order    []string     `bson:"order,omitempty"`
}

func (n *FieldNode) IsLeaf() bool {
	return n.Schema != nil
}

func (n *FieldNode) IsGroup() bool {
	return n.Schema == nil && n.Children != nil
}

func (n *FieldNode) IsList() bool {
	return n.List != nil
}

type Template struct {
	ID                   string                    `bson:"_id,omitempty"`
	Name                 string                    `bson:"name"`
	State                State                     `bson:"state"`
	License              license.ID                `bson:"license,omitempty"`
	Fields               FieldGroup                `bson:"fields"`
	Default              bool                      `bson:"default"`
	SectionOrder         []string                  `bson:"section_order,omitempty"`
	NameLeaf             string                    `bson:"name_leaf,omitempty"`
	SectionDice          map[string]string         `bson:"section_dice,omitempty"`
	RowDice              map[string]string         `bson:"row_dice,omitempty"`
	NotD20Sections       []string                  `bson:"not_d20_sections,omitempty"`
	NotD20Rows           []string                  `bson:"not_d20_rows,omitempty"`
	Kinds                []plan.SheetKind          `bson:"kinds,omitempty"`
	GameSystemID         string                    `bson:"game_system,omitempty"`
	PromptGuidance       string                    `bson:"prompt_guidance,omitempty"`
	PromptGuidanceByKind map[plan.SheetKind]string `bson:"prompt_guidance_by_kind,omitempty"`
	ClassSubclass        *ClassSubclassRule        `bson:"class_subclass,omitempty"`
	SaveProficiencies    *SaveProficiencyRule      `bson:"save_proficiencies,omitempty"`
	ProficiencyBonus     *ProficiencyBonusRule     `bson:"proficiency_bonus,omitempty"`
	Actions              []ResetAction             `bson:"actions,omitempty"`
	CreatedAt            time.Time                 `bson:"created_at,omitempty"`
	UpdatedAt            time.Time                 `bson:"updated_at,omitempty"`
	rowIndex             *templateRowIndex
}

type FieldSchema struct {
	Type             string           `bson:"type"`
	Label            string           `bson:"label"`
	Formula          string           `bson:"formula"`
	DependsOn        [][]string       `bson:"depends_on"`
	IsEditable       bool             `bson:"is_editable"`
	Default          float64          `bson:"default"`
	ExclusiveGroup   string           `bson:"exclusive_group,omitempty"`
	OptionLabel      string           `bson:"option_label,omitempty"`
	ColumnLabel      string           `bson:"column_label,omitempty"`
	Generatable      bool             `bson:"generatable,omitempty"`
	GeneratableKinds []plan.SheetKind `bson:"generatable_kinds,omitempty"`
	GenerationEnum   []string         `bson:"generation_enum,omitempty"`
	GenerationValues []float64        `bson:"generation_values,omitempty"`
	NotGeneratable   bool             `bson:"not_generatable,omitempty"`
	PreferDefault    bool             `bson:"prefer_default,omitempty"`
	Flag             bool             `bson:"flag,omitempty"`
	Min              *float64         `bson:"min,omitempty"`
	Max              *float64         `bson:"max,omitempty"`
	Integer          bool             `bson:"integer,omitempty"`
	Allowed          []float64        `bson:"allowed,omitempty"`
	MaxLength        *int             `bson:"max_length,omitempty"`
	Aggregate        *AggregateSchema `bson:"aggregate,omitempty"`
}

func (s *FieldSchema) GeneratableFor(kind plan.SheetKind) bool {
	if !s.Generatable {
		return false
	}
	return len(s.GeneratableKinds) == 0 || slices.Contains(s.GeneratableKinds, kind)
}

func (s *FieldSchema) SeedValue() any {
	switch s.Type {
	case fieldTypeText:
		return ""
	case fieldTypeBool:
		return false
	default:
		return s.Default
	}
}
