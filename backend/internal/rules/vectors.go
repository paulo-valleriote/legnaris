package rules

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"

	sharedjson "legnaris/backend/shared/json"
)

const fusionConstant = 60

type VectorHeader struct {
	Model  string `json:"model"`
	Digest string `json:"digest"`
	Corpus string `json:"corpus_sha256"`
	Size   int    `json:"dimensions"`
}

type VectorIndex struct {
	digest   string
	passages []Passage
	vectors  [][]float32
}

func PassageInput(passage Passage) string {
	return "title: " + passage.Name + " | text: " + passage.Text
}

func QuestionInput(question string) string {
	return "task: search result | query: " + question
}

func Fingerprint(passages []Passage) string {
	hash := sha256.New()
	for _, passage := range passages {
		_, _ = fmt.Fprintf(hash, "%q %q\n", passage.ID, PassageInput(passage))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func EncodeVectors(model, digest string, passages []Passage, vectors [][]float32) ([]byte, error) {
	if len(vectors) == 0 || len(vectors) != len(passages) || len(vectors[0]) == 0 {
		return nil, fmt.Errorf("%d vectors for %d passages", len(vectors), len(passages))
	}
	header := VectorHeader{Model: model, Digest: digest, Corpus: Fingerprint(passages), Size: len(vectors[0])}
	line, err := json.Marshal(header)
	if err != nil {
		return nil, fmt.Errorf("encode vector header: %w", err)
	}
	out := bytes.NewBuffer(append(line, '\n'))
	for i, vector := range vectors {
		if len(vector) != header.Size {
			return nil, fmt.Errorf("vector %d has %d dimensions, not %d", i, len(vector), header.Size)
		}
		if err := binary.Write(out, binary.LittleEndian, vector); err != nil {
			return nil, fmt.Errorf("encode vector %d: %w", i, err)
		}
	}
	return out.Bytes(), nil
}

func DecodeVectors(raw []byte, model, digest string, passages []Passage) (*VectorIndex, error) {
	line, body, found := bytes.Cut(raw, []byte{'\n'})
	if !found {
		return nil, fmt.Errorf("vectors have no header")
	}
	var header VectorHeader
	if err := sharedjson.DecodeBytes(line, &header); err != nil {
		return nil, fmt.Errorf("decode vector header: %w", err)
	}
	if header.Model != model || header.Digest != digest || header.Corpus != Fingerprint(passages) {
		return nil, fmt.Errorf("vectors are stale: built for another model or other passages")
	}
	if header.Size <= 0 || len(body) != 4*header.Size*len(passages) {
		return nil, fmt.Errorf("vectors have the wrong length")
	}
	index := &VectorIndex{digest: digest, passages: passages, vectors: make([][]float32, len(passages))}
	reader := bytes.NewReader(body)
	for i := range index.vectors {
		index.vectors[i] = make([]float32, header.Size)
		if err := binary.Read(reader, binary.LittleEndian, index.vectors[i]); err != nil {
			return nil, fmt.Errorf("decode vector %d: %w", i, err)
		}
	}
	return index, nil
}

func (index *VectorIndex) Search(question []float32, limit int) ([]Hit, error) {
	hits := make([]Hit, 0, len(index.vectors))
	for i, vector := range index.vectors {
		if len(question) != len(vector) {
			return nil, fmt.Errorf("question has %d dimensions, not %d", len(question), len(vector))
		}
		score := 0.0
		for j, value := range vector {
			score += float64(value) * float64(question[j])
		}
		if math.IsNaN(score) {
			return nil, fmt.Errorf("score of passage %q is not a number", index.passages[i].ID)
		}
		hits = append(hits, Hit{Passage: index.passages[i], Score: score})
	}
	return rank(hits, limit), nil
}

func Fuse(limit int, rankings ...[]Hit) []Hit {
	scores := map[string]float64{}
	passages := map[string]Passage{}
	for _, ranking := range rankings {
		for position, hit := range ranking {
			scores[hit.Passage.ID] += 1 / float64(fusionConstant+position+1)
			passages[hit.Passage.ID] = hit.Passage
		}
	}
	hits := make([]Hit, 0, len(scores))
	for id, score := range scores {
		hits = append(hits, Hit{Passage: passages[id], Score: score})
	}
	return rank(hits, limit)
}

func rank(hits []Hit, limit int) []Hit {
	slices.SortFunc(hits, func(a, b Hit) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Passage.ID, b.Passage.ID))
	})
	return hits[:max(0, min(limit, len(hits)))]
}
