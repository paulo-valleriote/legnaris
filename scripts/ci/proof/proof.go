package proof

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	sharedjson "legnaris/backend/shared/json"
)

type Outcome string

const (
	Passed    Outcome = "passed"
	Failed    Outcome = "failed"
	Skipped   Outcome = "skipped"
	NoCompile Outcome = "did not compile"
	NotLoaded Outcome = "did not load"
	NotRun    Outcome = "did not run"
)

type Verdict string

const (
	Proved       Verdict = "proved"
	NotProving   Verdict = "does not prove the change"
	Inconclusive Verdict = "inconclusive"
	NotVerified  Verdict = "not verified"
	Broken       Verdict = "broken test"
)

type Result struct {
	Package string
	Test    string
	Base    Outcome
	Head    Outcome
}

func (r Result) Verdict() Verdict {
	switch {
	case r.Head == Failed:
		return Broken
	case r.Head != Passed:
		return NotVerified
	case r.Base == Failed:
		return Proved
	case r.Base == Passed:
		return NotProving
	case r.Base == NoCompile || r.Base == NotLoaded:
		return Inconclusive
	default:
		return NotVerified
	}
}

func Blocks(results []Result) bool {
	return slices.ContainsFunc(results, func(r Result) bool { return r.Verdict() == NotProving })
}

func Tests(source []byte) (map[string]string, error) {
	tests := map[string]string{}
	if len(source) == 0 {
		return tests, nil
	}
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "", source, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse test file: %w", err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isTest(fn) {
			continue
		}
		var body bytes.Buffer
		if err := printer.Fprint(&body, files, fn); err != nil {
			return nil, fmt.Errorf("print %s: %w", fn.Name.Name, err)
		}
		tests[fn.Name.Name] = body.String()
	}
	return tests, nil
}

func isTest(fn *ast.FuncDecl) bool {
	rest, found := strings.CutPrefix(fn.Name.Name, "Test")
	if !found || fn.Recv != nil || fn.Name.Name == "TestMain" || fn.Type.Params.NumFields() != 1 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(first)
}

func Changed(base, head map[string]string) []string {
	var names []string
	for name, body := range head {
		if base[name] != body {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

type event struct {
	Action      string `json:"Action"`
	Test        string `json:"Test"`
	FailedBuild string `json:"FailedBuild"`
}

func Outcomes(output []byte, names []string) map[string]Outcome {
	finished := map[string]Outcome{"pass": Passed, "fail": Failed, "skip": Skipped}
	seen := map[string]Outcome{}
	missing := NotRun
	for _, line := range bytes.Split(output, []byte("\n")) {
		var e event
		if sharedjson.DecodeBytes(line, &e) != nil {
			continue
		}
		if e.Action == "build-fail" || e.FailedBuild != "" {
			missing = NoCompile
		}
		if outcome, ok := finished[e.Action]; ok && e.Test != "" {
			seen[e.Test] = outcome
		}
	}
	outcomes := make(map[string]Outcome, len(names))
	for _, name := range names {
		outcome, ok := seen[name]
		if !ok {
			outcome = missing
		}
		outcomes[name] = outcome
	}
	return outcomes
}

func Markdown(results []Result, uncovered []string) string {
	var out strings.Builder
	out.WriteString("## Test proof\n\nA new or changed test that passes without the change blocks the merge; the `no-tests:refactor` label, followed by a re-run of the failed jobs, lifts that.\n\n")
	if len(results) == 0 {
		out.WriteString("**Not covered:** no new or changed Go test function.\n")
	} else {
		writeTable(&out, "Package", results)
	}
	for _, note := range uncovered {
		fmt.Fprintf(&out, "\n**Not covered:** %s\n", note)
	}
	return out.String()
}

func writeTable(out *strings.Builder, place string, results []Result) {
	proved := 0
	for _, r := range results {
		if r.Verdict() == Proved {
			proved++
		}
	}
	fmt.Fprintf(out, "**%d of %d** new or changed tests fail on the base and pass on the branch.\n\n", proved, len(results))
	fmt.Fprintf(out, "| Test | %s | Base | Branch | Verdict |\n|---|---|---|---|---|\n", place)
	clean := strings.NewReplacer("|", `\|`, "`", "'", "\n", " ", "\r", " ")
	for _, r := range results {
		fmt.Fprintf(out, "| `%s` | `%s` | %s | %s | %s |\n", clean.Replace(r.Test), clean.Replace(r.Package), r.Base, r.Head, r.Verdict())
	}
}
