package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"legnaris/backend/internal/rules"
)

func main() {
	path := flag.String("intents", "evals/retrieval/intents.json", "player intents to measure the search with")
	flag.Parse()
	if err := run(*path, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "retrievaleval:", err)
		os.Exit(1)
	}
}

func run(path string, out io.Writer) error {
	corpus, err := rules.Load()
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	intents, err := rules.DecodeIntents(raw, corpus.Passages)
	if err != nil {
		return err
	}
	for _, score := range rules.Evaluate(rules.NewIndex(corpus.Passages), intents) {
		if _, err := fmt.Fprintln(out, score); err != nil {
			return err
		}
	}
	return nil
}
