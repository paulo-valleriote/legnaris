package rules

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const QuestionTimeout = 2 * time.Second

var errNoEmbeddings = errors.New("no embedding model or vectors")

type FallbackObserver interface {
	SearchFallback()
}

type Retriever struct {
	Text     *Index
	Vectors  *VectorIndex
	Embed    func(ctx context.Context, question string) ([]float32, error)
	Digest   func(ctx context.Context) (string, error)
	Observer FallbackObserver
}

type Retrieval struct {
	Hits     []Hit
	Fallback error
}

func (retriever Retriever) Retrieve(ctx context.Context, question string, limit int) Retrieval {
	read := clip(question)
	if len(tokenize(read)) == 0 {
		return Retrieval{}
	}
	hits, err := retriever.semantic(ctx, read, limit)
	if err != nil {
		if retriever.Observer != nil {
			retriever.Observer.SearchFallback()
		}
		return Retrieval{Hits: retriever.Text.Search(question, limit), Fallback: err}
	}
	return Retrieval{Hits: hits}
}

func (retriever Retriever) semantic(ctx context.Context, question string, limit int) ([]Hit, error) {
	if retriever.Vectors == nil || retriever.Embed == nil || retriever.Digest == nil {
		return nil, errNoEmbeddings
	}
	ctx, cancel := context.WithTimeout(ctx, QuestionTimeout)
	defer cancel()
	digest, err := retriever.Digest(ctx)
	if err != nil {
		return nil, fmt.Errorf("read model digest: %w", err)
	}
	if digest != retriever.Vectors.digest {
		return nil, fmt.Errorf("model %q is not the build of the vectors", digest)
	}
	vector, err := retriever.Embed(ctx, QuestionInput(question))
	if err != nil {
		return nil, fmt.Errorf("embed question: %w", err)
	}
	return retriever.Vectors.Search(vector, limit)
}
