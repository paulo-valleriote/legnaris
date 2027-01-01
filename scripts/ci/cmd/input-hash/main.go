package main

import (
	"fmt"
	"io"
	"os"

	"legnaris/scripts/ci/gate"
)

func main() {
	os.Exit(run(".github/workflows/ci.yml", os.Stdin, os.Stdout, os.Stderr))
}

func run(workflow string, index io.Reader, stdout, stderr io.Writer) int {
	if err := write(workflow, index, stdout); err != nil {
		_, _ = fmt.Fprintln(stderr, "input-hash:", err)
		return 1
	}
	return 0
}

func write(workflow string, index io.Reader, stdout io.Writer) error {
	source, err := os.ReadFile(workflow)
	if err != nil {
		return err
	}
	filters, err := gate.PathFilters(source)
	if err != nil {
		return err
	}
	records, err := io.ReadAll(index)
	if err != nil {
		return err
	}
	for _, area := range []string{"go", "web"} {
		hash, err := gate.InputHash(filters[area], string(records))
		if err != nil {
			return fmt.Errorf("%s: %w", area, err)
		}
		if _, err := fmt.Fprintf(stdout, "%s=%s\n", area, hash); err != nil {
			return err
		}
	}
	return nil
}
