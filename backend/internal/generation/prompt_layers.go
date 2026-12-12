package generation

import (
	"fmt"
	"strings"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"
)

type PromptLayers struct {
	Preamble string
	Brief    string
	Guidance string
	Fields   string
	Schema   string
}

func MeasurePromptLayers(tmpl *template.Template, kind plan.SheetKind) (PromptLayers, error) {
	if tmpl == nil {
		return PromptLayers{}, ErrNoTemplate
	}
	schema, err := OutputSchema(tmpl, kind)
	if err != nil {
		return PromptLayers{}, err
	}
	brief, _ := template.DefaultGameSystems().Brief(tmpl.GameSystemID)
	var fields strings.Builder
	writeFields(&fields, tmpl.Fields, "", kind)
	return PromptLayers{
		Preamble: fmt.Sprintf(systemPreamble, sheetSubject(kind)),
		Brief:    brief,
		Guidance: tmpl.GuidanceFor(kind),
		Fields:   fields.String(),
		Schema:   string(schema),
	}, nil
}
