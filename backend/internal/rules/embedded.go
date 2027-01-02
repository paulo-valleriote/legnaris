package rules

import (
	"bytes"
	_ "embed"
	"fmt"

	sharedjson "legnaris/backend/shared/json"
)

const EmbeddingModel = "embeddinggemma:300m"

//go:embed data/vectors.bin
var shippedVectors []byte

func LoadVectors(corpus *Corpus) (*VectorIndex, error) {
	return loadVectors(shippedVectors, corpus)
}

func loadVectors(raw []byte, corpus *Corpus) (*VectorIndex, error) {
	line, _, found := bytes.Cut(raw, []byte{'\n'})
	if !found {
		return nil, fmt.Errorf("vectors have no header")
	}
	var header VectorHeader
	if err := sharedjson.DecodeBytes(line, &header); err != nil {
		return nil, fmt.Errorf("decode vector header: %w", err)
	}
	if header.Model != EmbeddingModel {
		return nil, fmt.Errorf("vectors are built for %q, not %q", header.Model, EmbeddingModel)
	}
	return DecodeVectors(raw, header.Model, header.Digest, corpus.Passages)
}
