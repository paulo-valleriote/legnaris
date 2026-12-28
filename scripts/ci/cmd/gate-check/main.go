package main

import (
	"fmt"
	"io"
	"os"

	"legnaris/scripts/ci/gate"
)

func main() {
	os.Exit(run(os.Getenv("NEEDS"), os.Getenv("SKIPPABLE"), os.Stdout, os.Stderr))
}

func run(needs, skippable string, stdout, stderr io.Writer) int {
	failures, err := gate.Failures(needs, skippable)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "gate-check:", err)
		return 2
	}
	for _, failure := range failures {
		_, _ = fmt.Fprintln(stderr, "gate-check:", failure)
	}
	if len(failures) > 0 {
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "gate-check: every required job passed")
	return 0
}
