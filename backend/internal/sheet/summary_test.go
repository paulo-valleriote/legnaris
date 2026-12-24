package sheet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/template"
)

func summaryCharacterTemplate() *template.Template {
	return &template.Template{
		Fields: template.FieldGroup{
			"identity": {Children: template.FieldGroup{
				"class": {Schema: &template.FieldSchema{Type: "text"}},
				"level": {Schema: &template.FieldSchema{Type: "number"}},
			}},
		},
		ClassSubclass: &template.ClassSubclassRule{
			Class: []string{"identity", "class"},
			Level: []string{"identity", "level"},
		},
	}
}

func summaryStatBlockTemplate() *template.Template {
	return &template.Template{
		Fields: template.FieldGroup{
			"identity": {Children: template.FieldGroup{
				"challengeRating": {Schema: &template.FieldSchema{Type: "number"}},
			}},
		},
	}
}

func characterData(class any, level any) map[string]any {
	identity := map[string]any{}
	if class != nil {
		identity["class"] = class
	}
	if level != nil {
		identity["level"] = level
	}
	return map[string]any{"identity": identity}
}

func statBlockData(cr any) map[string]any {
	return map[string]any{"identity": map[string]any{"challengeRating": cr}}
}

func TestSummary(t *testing.T) {
	tests := []struct {
		name string
		tmpl *template.Template
		data map[string]any
		want string
	}{
		{
			name: "Edge: a nil template has no summary",
			tmpl: nil,
			data: characterData("Wizard", int32(3)),
			want: "",
		},
		{
			name: "Edge: a template with neither a class level nor a challenge rating has no summary",
			tmpl: &template.Template{Fields: template.FieldGroup{}},
			data: characterData("Wizard", int32(3)),
			want: "",
		},
		{
			name: "Edge: a missing class is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData(nil, int32(3)),
			want: "",
		},
		{
			name: "Edge: a blank class after trimming is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("  \t ", int32(3)),
			want: "",
		},
		{
			name: "Edge: a class that is not text is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData(float64(4), int32(3)),
			want: "",
		},
		{
			name: "Edge: a missing level is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Wizard", nil),
			want: "",
		},
		{
			name: "Edge: level 0 is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Wizard", int32(0)),
			want: "",
		},
		{
			name: "Edge: level 21 is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Wizard", int64(21)),
			want: "",
		},
		{
			name: "Edge: a negative level is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Wizard", float64(-1)),
			want: "",
		},
		{
			name: "Edge: a fractional level is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Wizard", float64(2.5)),
			want: "",
		},
		{
			name: "Edge: a level stored as text is an empty summary",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Wizard", "3"),
			want: "",
		},
		{
			name: "Edge: a sheet with no data has no summary",
			tmpl: summaryCharacterTemplate(),
			data: nil,
			want: "",
		},
		{
			name: "Edge: a missing challenge rating is an empty summary",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(nil),
			want: "",
		},
		{
			name: "Edge: a fractional challenge rating that is not an SRD value is an empty summary",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(1.5)),
			want: "",
		},
		{
			name: "Edge: a challenge rating of 0.3 is an empty summary",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(0.3)),
			want: "",
		},
		{
			name: "Edge: a challenge rating above 30 is an empty summary",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(int32(31)),
			want: "",
		},
		{
			name: "Edge: a negative challenge rating is an empty summary",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(-0.5)),
			want: "",
		},
		{
			name: "Happy path: a character shows its class and level",
			tmpl: summaryCharacterTemplate(),
			data: characterData(" Wizard ", int32(3)),
			want: "Wizard 3",
		},
		{
			name: "Happy path: a character at the level bounds keeps the value",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Fighter", int64(20)),
			want: "Fighter 20",
		},
		{
			name: "Happy path: a whole float level reads as the same level",
			tmpl: summaryCharacterTemplate(),
			data: characterData("Rogue", float64(1)),
			want: "Rogue 1",
		},
		{
			name: "Happy path: a fractional challenge rating shows as a fraction",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(0.125)),
			want: "CR 1/8",
		},
		{
			name: "Happy path: a quarter challenge rating shows as 1/4",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(0.25)),
			want: "CR 1/4",
		},
		{
			name: "Happy path: a half challenge rating shows as 1/2",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(0.5)),
			want: "CR 1/2",
		},
		{
			name: "Happy path: a whole challenge rating shows as the number",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(int64(7)),
			want: "CR 7",
		},
		{
			name: "Happy path: the top challenge rating is 30",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(int32(30)),
			want: "CR 30",
		},
		{
			name: "Happy path: challenge rating zero shows as 0",
			tmpl: summaryStatBlockTemplate(),
			data: statBlockData(float64(0)),
			want: "CR 0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, sheet.Summary(tc.tmpl, tc.data))
		})
	}
}
