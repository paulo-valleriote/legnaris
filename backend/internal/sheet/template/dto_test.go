package template

import (
	"bytes"
	"encoding/json"
	"testing"

	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dtoLeaf(dto TemplateDTO) *FieldSchemaDTO {
	return dto.Fields["derived"].Children["armorClass"].Schema
}

func TestTemplateToDTO_DoesNotAliasFields(t *testing.T) {
	tests := []struct {
		name   string
		tamper func(dto *TemplateDTO)
	}{
		{
			name: "Happy path: rewrite a dependency path segment",
			tamper: func(dto *TemplateDTO) {
				dependsOn := dtoLeaf(*dto).DependsOn
				dependsOn[0][0] = "tampered"
			},
		},
		{
			name: "Edge: append a dependency path",
			tamper: func(dto *TemplateDTO) {
				schema := dtoLeaf(*dto)
				schema.DependsOn = append(schema.DependsOn, []string{"tampered"})
			},
		},
		{
			name: "Edge: rewrite the last segment of the widest path",
			tamper: func(dto *TemplateDTO) {
				dependsOn := dtoLeaf(*dto).DependsOn
				last := dependsOn[len(dependsOn)-1]
				last[len(last)-1] = "tampered"
			},
		},
		{
			name: "Edge: rewrite a schema scalar",
			tamper: func(dto *TemplateDTO) {
				schema := dtoLeaf(*dto)
				schema.Formula = "tampered"
				schema.IsEditable = !schema.IsEditable
				schema.OptionLabel = "tampered"
			},
		},
		{
			name: "Edge: add a field to a nested group",
			tamper: func(dto *TemplateDTO) {
				dto.Fields["derived"].Children["tampered"] = FieldNodeDTO{}
			},
		},
		{
			name: "Edge: add a field to the top-level group",
			tamper: func(dto *TemplateDTO) {
				dto.Fields["tampered"] = FieldNodeDTO{}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := cloneTemplate(fantasyV1Template)
			untampered := before.ToDTO()

			dto := fantasyV1Template.ToDTO()
			tc.tamper(&dto)
			require.NotEqual(t, untampered, dto, "tampering must actually write through the DTO")

			assert.Equal(t, before, fantasyV1Template,
				"mutating the DTO changed the registered template")
		})
	}
}

func TestTemplateToDTO_HappyPath_KeepsDependencyContents(t *testing.T) {
	original := fantasyV1Template.Fields["derived"].Children["armorClass"].Schema
	require.NotEmpty(t, original.DependsOn)

	dto := fantasyV1Template.ToDTO()
	leaf := dtoLeaf(dto)

	assert.Equal(t, original.DependsOn, leaf.DependsOn)
	assert.Equal(t, original.Type, leaf.Type)
	assert.Equal(t, original.Label, leaf.Label)
	assert.Equal(t, original.Formula, leaf.Formula)
	assert.Equal(t, original.IsEditable, leaf.IsEditable)
	assert.InDelta(t, original.Default, leaf.Default, 1e-9)
	assert.Equal(t, fantasyV1Template.ID, dto.ID)
	assert.Equal(t, fantasyV1Template.Name, dto.Name)
	assert.Equal(t, fantasyV1Template.Default, dto.Default)
}

func TestTemplateToDTO_Edge_NilDependsOn(t *testing.T) {
	schema := &FieldSchema{Type: fieldTypeNumber, IsEditable: true}

	dto := schema.toDTO()

	require.NotNil(t, dto)
	assert.Nil(t, dto.DependsOn)
}

func TestFieldSchemaDTO_MarshalJSON_ExclusiveGroup(t *testing.T) {
	tests := []struct {
		name           string
		exclusiveGroup string
		want           string
	}{
		{
			name:           "Happy path: a declared group is serialized",
			exclusiveGroup: "armorClassAbility",
			want:           `{"type":"number","label":"","is_editable":true,"default":0,"exclusive_group":"armorClassAbility"}`,
		},
		{
			name:           "Edge: an empty group omits the key",
			exclusiveGroup: "",
			want:           `{"type":"number","label":"","is_editable":true,"default":0}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(FieldSchemaDTO{
				Type:           fieldTypeNumber,
				IsEditable:     true,
				ExclusiveGroup: tc.exclusiveGroup,
			})
			require.NoError(t, err)

			assert.JSONEq(t, tc.want, string(raw))
		})
	}
}

func TestFieldSchemaToDTO_CopiesExclusiveGroup(t *testing.T) {
	source := &FieldSchema{
		Type:           fieldTypeNumber,
		IsEditable:     true,
		ExclusiveGroup: "armorClassAbility",
	}

	dto := source.toDTO()
	require.NotNil(t, dto)
	assert.Equal(t, "armorClassAbility", dto.ExclusiveGroup)

	dto.ExclusiveGroup = "tampered"
	assert.Equal(t, "armorClassAbility", source.ExclusiveGroup,
		"mutating the DTO changed the source schema")
}

func TestFieldSchemaDTO_MarshalJSON_OptionLabel(t *testing.T) {
	tests := []struct {
		name        string
		optionLabel string
		want        string
	}{
		{
			name:        "Happy path: a declared label is serialized",
			optionLabel: "Dexterity",
			want:        `{"type":"number","label":"","is_editable":true,"default":0,"option_label":"Dexterity"}`,
		},
		{
			name:        "Edge: an empty label omits the key",
			optionLabel: "",
			want:        `{"type":"number","label":"","is_editable":true,"default":0}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(FieldSchemaDTO{
				Type:        fieldTypeNumber,
				IsEditable:  true,
				OptionLabel: tc.optionLabel,
			})
			require.NoError(t, err)

			assert.JSONEq(t, tc.want, string(raw))
		})
	}
}

func TestFieldSchemaToDTO_CopiesOptionLabel(t *testing.T) {
	source := &FieldSchema{
		Type:        fieldTypeNumber,
		IsEditable:  true,
		OptionLabel: "Charisma",
	}

	dto := source.toDTO()
	require.NotNil(t, dto)
	assert.Equal(t, "Charisma", dto.OptionLabel)

	dto.OptionLabel = "tampered"
	assert.Equal(t, "Charisma", source.OptionLabel,
		"mutating the DTO changed the source schema")
}

func TestFieldSchemaToDTO_CopiesColumnLabel(t *testing.T) {
	source := &FieldSchema{
		Type:        fieldTypeNumber,
		IsEditable:  true,
		ColumnLabel: "Bonus",
	}

	dto := source.toDTO()
	require.NotNil(t, dto)
	assert.Equal(t, "Bonus", dto.ColumnLabel)

	dto.ColumnLabel = "tampered"
	assert.Equal(t, "Bonus", source.ColumnLabel,
		"mutating the DTO changed the source schema")
}

func TestFieldNodeToDTO_CopiesTableMetadata(t *testing.T) {
	source := FieldNode{
		Children: FieldGroup{
			"bonus": {Schema: &FieldSchema{Type: fieldTypeNumber}},
		},
		Label:   "Attack 1",
		Columns: []string{"name", "damage", "bonus"},
	}

	dto := source.toDTO()
	require.NotNil(t, dto)
	assert.Equal(t, "Attack 1", dto.Label)
	assert.Equal(t, []string{"name", "damage", "bonus"}, dto.Columns)

	dto.Columns[0] = "tampered"
	assert.Equal(t, "name", source.Columns[0],
		"mutating the DTO Columns changed the source node")
}

func TestFieldNodeDTO_MarshalJSON_TableMetadata(t *testing.T) {
	tests := []struct {
		name string
		node FieldNodeDTO
		want string
	}{
		{
			name: "Happy path: a table group serializes label and columns",
			node: FieldNodeDTO{
				Children: FieldGroupDTO{"bonus": {}},
				Label:    "Attack 1",
				Columns:  []string{"name", "damage", "bonus"},
			},
			want: `{"children":{"bonus":{}},"label":"Attack 1","columns":["name","damage","bonus"]}`,
		},
		{
			name: "Edge: a group without table metadata omits both keys",
			node: FieldNodeDTO{Children: FieldGroupDTO{"bonus": {}}},
			want: `{"children":{"bonus":{}}}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.node)
			require.NoError(t, err)

			assert.JSONEq(t, tc.want, string(raw))
		})
	}
}

func TestTemplateToDTO_Edge_NilSchema(t *testing.T) {
	node := FieldNode{Children: FieldGroup{"dexterity": {Schema: &FieldSchema{Type: fieldTypeNumber}}}}

	dto := node.toDTO()

	assert.Nil(t, dto.Schema)
	assert.Contains(t, dto.Children, "dexterity")
}

func topLevelFieldKeys(t *testing.T, raw []byte) []string {
	t.Helper()

	decoder := json.NewDecoder(bytes.NewReader(raw))
	_, err := decoder.Token()
	require.NoError(t, err, "payload must open as an object")

	for decoder.More() {
		token, err := decoder.Token()
		require.NoError(t, err)
		key, ok := token.(string)
		require.True(t, ok, "object keys must be strings")
		if key != "fields" {
			var skip json.RawMessage
			require.NoError(t, decoder.Decode(&skip))
			continue
		}

		_, err = decoder.Token()
		require.NoError(t, err, "fields must open as an object")
		keys := []string{}
		for decoder.More() {
			token, err := decoder.Token()
			require.NoError(t, err)
			key, ok := token.(string)
			require.True(t, ok, "field keys must be strings")
			keys = append(keys, key)
			var skip json.RawMessage
			require.NoError(t, decoder.Decode(&skip))
		}
		return keys
	}

	t.Fatal("payload has no fields object")
	return nil
}

func TestTemplateDTO_MarshalJSON_SectionOrder(t *testing.T) {
	raw, err := json.Marshal(fantasyV1Template.ToDTO())
	require.NoError(t, err)

	assert.Equal(t, fantasyV1Template.SectionOrder, topLevelFieldKeys(t, raw))
}

func TestTemplateDTO_MarshalJSON_Edge_OrderFallbacks(t *testing.T) {
	tests := []struct {
		name  string
		order []string
		want  []string
	}{
		{
			name:  "Edge: no order at all falls back to alphabetical",
			order: nil,
			want:  []string{"config", "identity", "stats"},
		},
		{
			name:  "Edge: ghost and duplicate entries in the order are skipped",
			order: []string{"stats", "ghost", "stats", "config"},
			want:  []string{"stats", "config", "identity"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dto := TemplateDTO{
				ID:           "test",
				Name:         "Test",
				Default:      true,
				SectionOrder: tc.order,
				Fields: FieldGroupDTO{
					"stats":    {},
					"identity": {},
					"config":   {},
				},
			}

			raw, err := json.Marshal(dto)
			require.NoError(t, err)

			assert.Equal(t, tc.want, topLevelFieldKeys(t, raw))
		})
	}
}

func TestTemplateDTO_MarshalJSON_PayloadKeys(t *testing.T) {
	tests := []struct {
		name string
		tmpl Template
		want []string
	}{
		{name: "Edge: zero template emits only the base keys", tmpl: Template{}, want: []string{"default", "fields", "id", "license", "name"}},
		{name: "Happy path: fantasy_v1 emits base keys, kinds and dice, no suggested_pins", tmpl: fantasyV1Template, want: []string{"default", "dice", "fields", "id", "kinds", "license", "name"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.tmpl.ToDTO())
			require.NoError(t, err)

			var payload map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(raw, &payload))
			keys := make([]string, 0, len(payload))
			for key := range payload {
				keys = append(keys, key)
			}
			assert.ElementsMatch(t, tc.want, keys)
			assert.NotContains(t, payload, "suggested_pins")
		})
	}
}

func TestTemplateDTO_MarshalJSON_Kinds(t *testing.T) {
	tests := []struct {
		name  string
		kinds []plan.SheetKind
		want  string
	}{
		{
			name:  "Happy path: a template serving every kind carries them in declared order",
			kinds: []plan.SheetKind{plan.KindCharacter, plan.KindNPC, plan.KindEnemy},
			want:  `["character","npc","enemy"]`,
		},
		{
			name:  "Edge: a single-kind template carries exactly that kind",
			kinds: []plan.SheetKind{plan.KindNPC},
			want:  `["npc"]`,
		},
		{
			name:  "Edge: a template without kinds omits the key",
			kinds: nil,
			want:  ``,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(Template{ID: "test", Kinds: tc.kinds}.ToDTO())
			require.NoError(t, err)

			var payload map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(raw, &payload))
			if tc.want == "" {
				assert.NotContains(t, payload, "kinds")
				return
			}
			require.Contains(t, payload, "kinds")
			assert.JSONEq(t, tc.want, string(payload["kinds"]))
		})
	}
}

func TestTemplateToDTO_CopiesKinds(t *testing.T) {
	source := Template{ID: "test", Kinds: []plan.SheetKind{plan.KindCharacter}}

	dto := source.ToDTO()
	require.Len(t, dto.Kinds, 1)

	dto.Kinds[0] = plan.KindEnemy
	assert.Equal(t, plan.KindCharacter, source.Kinds[0],
		"mutating the DTO changed the registered template")
}
