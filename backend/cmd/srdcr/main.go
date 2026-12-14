package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type output struct {
	Version     string      `json:"version"`
	Source      string      `json:"source"`
	License     string      `json:"license"`
	SourceSHA   string      `json:"source_sha256"`
	SourcePages int         `json:"source_pages"`
	XPByCR      []XPRow     `json:"xp_by_cr"`
	PBByCR      []PBRow     `json:"proficiency_bonus_by_cr"`
	Budgets     []BudgetRow `json:"xp_budget_per_character"`
	Bands       []Band      `json:"stat_bands"`
}

func main() {
	in := flag.String("in", "", "SRD 5.2.1 text extracted by scripts/srd/extract-text.mjs")
	out := flag.String("out", "", "catalog JSON to write")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: srdcr -in <srd.txt> -out <challenge.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	doc, err := Parse(string(raw))
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
		os.Exit(1)
	}
	result := output{
		Version:     "srd-5.2.1+1",
		Source:      "System Reference Document 5.2.1 by Wizards of the Coast LLC, CC-BY-4.0",
		License:     "CC-BY-4.0",
		SourceSHA:   doc.SourceSHA256,
		SourcePages: doc.Pages,
		XPByCR:      doc.XPByCR,
		PBByCR:      doc.PBByCR,
		Budgets:     doc.Budgets,
		Bands:       doc.Bands,
	}
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "encode:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d XP rows, %d PB ranges, %d budget rows, %d CR bands\n", *out, len(doc.XPByCR), len(doc.PBByCR), len(doc.Budgets), len(doc.Bands))
}
