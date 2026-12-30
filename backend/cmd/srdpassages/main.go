package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"legnaris/backend/internal/rules"
)

func main() {
	in := flag.String("in", "", "SRD 5.2.1 text extracted by scripts/srd/extract-text.mjs")
	out := flag.String("out", "", "passages JSON to write")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: srdpassages -in <srd.txt> -out <passages.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	entries, err := rules.CatalogEntries()
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalog:", err)
		os.Exit(1)
	}
	corpus, err := Parse(string(raw), entries)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
		os.Exit(1)
	}
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(corpus); err != nil {
		fmt.Fprintln(os.Stderr, "encode:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d passages, %d entries missing\n", *out, len(corpus.Passages), len(corpus.Missing))
}
