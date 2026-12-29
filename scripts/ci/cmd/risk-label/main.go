package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	sharedjson "legnaris/backend/shared/json"
	"legnaris/scripts/ci/risk"
)

const maxLineBytes = 4 << 20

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
	_, _ = fmt.Fprintln(stdout, label)
	for _, reason := range reasons {
		_, _ = fmt.Fprintln(stdout, "- "+strings.ReplaceAll(reason, "\n", " "))
	}
	return 0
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
