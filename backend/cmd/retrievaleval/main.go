package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"legnaris/backend/internal/platform/ollama"
	"legnaris/backend/internal/rules"
)

const (
	batchSize    = 16
	modelTimeout = 5 * time.Minute
	fusionDepth  = 50
)

type options struct {
	intents, vectors, url, model string
	build, embeddings            bool
}

func main() {
	var o options
	flag.StringVar(&o.intents, "intents", "evals/retrieval/intents.json", "player intents to measure the search with")
	flag.StringVar(&o.vectors, "vectors", "backend/internal/rules/data/vectors.bin", "passage vectors")
	flag.StringVar(&o.url, "ollama", "http://localhost:11434", "Ollama address")
	flag.StringVar(&o.model, "model", "embeddinggemma:300m", "Ollama embedding model")
	flag.BoolVar(&o.build, "build", false, "compute the passage vectors and exit")
	flag.BoolVar(&o.embeddings, "embeddings", false, "also measure embeddings and the combined ranking")
	flag.Parse()
	if err := run(context.Background(), o, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "retrievaleval:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, o options, out io.Writer) error {
	corpus, err := rules.Load()
	if err != nil {
		return err
	}
	model := ollama.New(o.url, o.model, modelTimeout)
	if o.build {
		return build(ctx, model, o.model, corpus.Passages, o.vectors, out)
	}
	raw, err := os.ReadFile(o.intents)
	if err != nil {
		return err
	}
	intents, err := rules.DecodeIntents(raw, corpus.Passages)
	if err != nil {
		return err
	}
	index := rules.NewIndex(corpus.Passages)
	text := func(question string) ([]rules.Hit, error) { return index.Search(question, fusionDepth), nil }
	if err := report(out, "text", text, intents); err != nil {
		return err
	}
	if !o.embeddings {
		return nil
	}
	return compare(ctx, model, o.model, corpus.Passages, index, intents, o.vectors, out)
}

func build(ctx context.Context, model *ollama.Client, name string, passages []rules.Passage, path string, out io.Writer) error {
	digest, err := model.Digest(ctx)
	if err != nil {
		return err
	}
	var vectors [][]float32
	started := time.Now()
	for batch := range slices.Chunk(passages, batchSize) {
		inputs := make([]string, len(batch))
		for i, passage := range batch {
			inputs[i] = rules.PassageInput(passage)
		}
		embedded, err := model.EmbedBatch(ctx, inputs)
		if err != nil {
			return err
		}
		vectors = append(vectors, embedded...)
	}
	raw, err := rules.EncodeVectors(name, digest, passages, vectors)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "embedded %d passages in %s, %d bytes\n", len(vectors), time.Since(started).Round(time.Second), len(raw))
	return err
}

func compare(ctx context.Context, model *ollama.Client, name string, passages []rules.Passage, index *rules.Index, intents []rules.Intent, path string, out io.Writer) error {
	digest, err := model.Digest(ctx)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	vectors, err := rules.DecodeVectors(raw, name, digest, passages)
	if err != nil {
		return err
	}
	if _, err := model.Embed(ctx, "warm up"); err != nil {
		return err
	}
	var latencies []time.Duration
	found := map[string][]rules.Hit{}
	semantic := func(question string) ([]rules.Hit, error) {
		started := time.Now()
		embedded, err := model.Embed(ctx, rules.QuestionInput(question))
		if err != nil {
			return nil, err
		}
		hits, err := vectors.Search(embedded, fusionDepth)
		latencies = append(latencies, time.Since(started))
		found[question] = hits
		return hits, err
	}
	if err := report(out, "embeddings", semantic, intents); err != nil {
		return err
	}
	combined := func(question string) ([]rules.Hit, error) {
		return rules.Fuse(fusionDepth, index.Search(question, fusionDepth), found[question]), nil
	}
	if err := report(out, "combined", combined, intents); err != nil {
		return err
	}
	memory, err := model.Memory(ctx)
	if err != nil {
		return err
	}
	slices.Sort(latencies)
	_, err = fmt.Fprintf(out, "%s: %d MB loaded, latency per question on CPU: median %s, max %s\n",
		name, memory/1e6, latencies[len(latencies)/2].Round(time.Millisecond), latencies[len(latencies)-1].Round(time.Millisecond))
	return err
}

func report(out io.Writer, ranking string, search func(string) ([]rules.Hit, error), intents []rules.Intent) error {
	scores, err := rules.Evaluate(search, intents)
	if err != nil {
		return err
	}
	for _, score := range scores {
		if _, err := fmt.Fprintln(out, ranking, score); err != nil {
			return err
		}
	}
	return nil
}
