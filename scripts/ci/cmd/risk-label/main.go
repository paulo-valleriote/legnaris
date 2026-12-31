package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	sharedjson "legnaris/backend/shared/json"
	"legnaris/scripts/ci/risk"
)

const (
	maxLineBytes   = 4 << 20
	maxReasons     = 100
	maxReasonRunes = 300
)

const commentMarker = "<!-- risk-label -->"

func main() {
	os.Exit(run(os.Stdin, os.Stdout, os.Stderr))
}

func run(stdin io.Reader, stdout, stderr io.Writer) int {
	files, err := readFiles(stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "risk-label:", err)
		return 2
	}
	label, reasons := risk.Assess(files)
	_, _ = fmt.Fprint(stdout, label+"\n"+comment(label, reasons))
	return 0
}

func comment(label string, reasons []string) string {
	if len(reasons) == 0 {
		reasons = []string{"every changed file is a style or a document"}
	}
	var b strings.Builder
	b.WriteString(commentMarker + "\n**" + label + "**\n\n```text\n")
	for _, reason := range reasons[:min(len(reasons), maxReasons)] {
		b.WriteString("- " + printable(reason) + "\n")
	}
	if hidden := len(reasons) - maxReasons; hidden > 0 {
		_, _ = fmt.Fprintf(&b, "- and %d more\n", hidden)
	}
	b.WriteString("```\n")
	return b.String()
}

func printable(s string) string {
	runes := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return ' '
		}
		return r
	}, s))
	return string(runes[:min(len(runes), maxReasonRunes)])
}

func readFiles(r io.Reader) ([]risk.File, error) {
	var files []risk.File
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64<<10), maxLineBytes)
	for scanner.Scan() {
		if len(strings.TrimSpace(scanner.Text())) == 0 {
			continue
		}
		var f risk.File
		if err := sharedjson.DecodeBytes(scanner.Bytes(), &f); err != nil {
			return nil, fmt.Errorf("decode changed file: %w", err)
		}
		if f.Filename == "" {
			return nil, fmt.Errorf("changed file without a name: %s", scanner.Text())
		}
		files = append(files, f)
	}
	return files, scanner.Err()
}
