package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validateProficiencyBonusTemplate() Template {
	return Template{
		Fields: FieldGroup{"identity": {Children: FieldGroup{
			"level":            genLeaf(FieldSchema{Type: fieldTypeNumber, Max: f64(20)}),
			"proficiencyBonus": genLeaf(FieldSchema{Type: fieldTypeNumber}),
		}}},
		ClassSubclass: &ClassSubclassRule{Level: []string{"identity", "level"}},
		ProficiencyBonus: &ProficiencyBonusRule{
			Path: []string{"identity", "proficiencyBonus"},
			Base: 2,
			Step: 4,
		},
	}
}

func TestValidateProficiencyBonus(t *testing.T) {
	t.Run("Happy path: a bounded level and a number path are valid", func(t *testing.T) {
		require.NoError(t, validateProficiencyBonus(validateProficiencyBonusTemplate()))
	})
	t.Run("Happy path: a template without the rule is valid", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.ProficiencyBonus = nil
		require.NoError(t, validateProficiencyBonus(tmpl))
	})
	t.Run("Error: a zero base is refused", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.ProficiencyBonus.Base = 0
		require.ErrorIs(t, validateProficiencyBonus(tmpl), ErrProficiencyBonusInvalid)
	})
	t.Run("Error: a zero step is refused", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.ProficiencyBonus.Step = 0
		require.ErrorIs(t, validateProficiencyBonus(tmpl), ErrProficiencyBonusInvalid)
	})
	t.Run("Error: a missing class rule is refused", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.ClassSubclass = nil
		require.ErrorIs(t, validateProficiencyBonus(tmpl), ErrProficiencyBonusInvalid)
	})
	t.Run("Error: an unbounded level is refused", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.Fields["identity"].Children["level"] = genLeaf(FieldSchema{Type: fieldTypeNumber})
		require.ErrorIs(t, validateProficiencyBonus(tmpl), ErrProficiencyBonusInvalid)
	})
	t.Run("Error: a path that does not resolve is refused", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.ProficiencyBonus.Path = []string{"identity", "missing"}
		require.ErrorIs(t, validateProficiencyBonus(tmpl), ErrProficiencyBonusInvalid)
	})
	t.Run("Error: a text path is refused", func(t *testing.T) {
		tmpl := validateProficiencyBonusTemplate()
		tmpl.Fields["identity"].Children["proficiencyBonus"] = genLeaf(FieldSchema{Type: fieldTypeText})
		require.ErrorIs(t, validateProficiencyBonus(tmpl), ErrProficiencyBonusInvalid)
	})
}

func TestFifthCharacterProficiencyBonusRule(t *testing.T) {
	character := fifthTemplateByID(t, fifthCharacterID)
	rule := character.ProficiencyBonus
	require.NotNil(t, rule)
	assert.Equal(t, 2, rule.Base)
	assert.Equal(t, 4, rule.Step)
	assert.Equal(t, []string{"identity", "proficiencyBonus"}, rule.Path)
}
