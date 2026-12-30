package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	sharedjson "legnaris/backend/shared/json"
)

type ollama struct {
	url, model string
}

type loaded struct {
	Models []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
		Size   int64  `json:"size"`
	} `json:"models"`
}

func (o *ollama) call(ctx context.Context, method, path string, body []byte, dst any) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, o.url+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("ollama %s: %w", path, err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(response.Body, sharedjson.MaxBodySize+1))
	if err != nil {
		return fmt.Errorf("ollama %s: %w", path, err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama %s: status %d: %s", path, response.StatusCode, raw)
	}
	return sharedjson.DecodeBytes(raw, &dst)
}

func (o *ollama) embed(ctx context.Context, inputs []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": o.model, "input": inputs, "truncate": false, "options": map[string]int{"num_gpu": 0}})
	if err != nil {
		return nil, err
	}
	var answer struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := o.call(ctx, http.MethodPost, "/api/embed", body, &answer); err != nil {
		return nil, err
	}
	if len(answer.Embeddings) != len(inputs) {
		return nil, fmt.Errorf("ollama returned %d vectors for %d inputs", len(answer.Embeddings), len(inputs))
	}
	return answer.Embeddings, nil
}

func (o *ollama) digest(ctx context.Context) (string, error) {
	var list loaded
	if err := o.call(ctx, http.MethodGet, "/api/tags", nil, &list); err != nil {
		return "", err
	}
	for _, model := range list.Models {
		if model.Name == o.model {
			return model.Digest, nil
		}
	}
	return "", fmt.Errorf("model %q is not pulled", o.model)
}

func (o *ollama) memory(ctx context.Context) (int64, error) {
	var list loaded
	if err := o.call(ctx, http.MethodGet, "/api/ps", nil, &list); err != nil {
		return 0, err
	}
	for _, model := range list.Models {
		if model.Name == o.model {
			return model.Size, nil
		}
	}
	return 0, fmt.Errorf("model %q is not loaded", o.model)
}
