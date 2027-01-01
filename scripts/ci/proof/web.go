package proof

import (
	"slices"
	"strings"
)

type WebTest struct {
	Name  string `json:"name"`
	ID    string `json:"id"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type WebCase struct {
	Line   int    `json:"line"`
	Status string `json:"status"`
}

type WebFile struct {
	Loaded bool      `json:"loaded"`
	Cases  []WebCase `json:"cases"`
}

func ChangedWeb(base, moved, head []WebTest) []WebTest {
	known := map[string]bool{}
	for _, test := range slices.Concat(base, moved) {
		known[test.ID] = true
	}
	return slices.DeleteFunc(slices.Clone(head), func(test WebTest) bool { return known[test.ID] })
}

func WebOutcome(files map[string]WebFile, file string, test WebTest) Outcome {
	report, found := files[file]
	if !found {
		return NotRun
	}
	if !report.Loaded {
		return NotLoaded
	}
	seen := map[string]bool{}
	for _, c := range report.Cases {
		if c.Line >= test.Start && c.Line <= test.End {
			seen[c.Status] = true
		}
	}
	switch {
	case seen["failed"]:
		return Failed
	case seen["passed"]:
		return Passed
	case len(seen) > 0:
		return Skipped
	default:
		return NotRun
	}
}

func WebMarkdown(results []Result, notes []string) string {
	var out strings.Builder
	out.WriteString("\n### Web tests (report only)\n\nThese verdicts never block the merge.\n\n")
	if len(results) == 0 {
		out.WriteString("No new or changed web test.\n")
	} else {
		writeTable(&out, "File", results)
	}
	for _, note := range notes {
		out.WriteString("\n**Note:** " + note + "\n")
	}
	return out.String()
}
