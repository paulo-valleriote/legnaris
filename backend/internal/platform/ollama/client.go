package ollama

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

const QuestionTimeout = 2 * time.Second

type Client struct {
	url, model string
	timeout    time.Duration
}

type modelList struct {
	Models []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
		Size   int64  `json:"size"`
	} `json:"models"`
}

func New(url, model string, timeout time.Duration) *Client {
	return &Client{url: url, model: model, timeout: timeout}
}

func (c *Client) Embed(ctx context.Context, input string) ([]float32, error) {
	vectors, err := c.EmbedBatch(ctx, []string{input})
	if err != nil {
		return nil, err
	}
	return vectors[0], nil
}

func (c *Client) EmbedBatch(ctx context.Context, inputs []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": c.model, "input": inputs, "truncate": false, "options": map[string]int{"num_gpu": 0}})
	if err != nil {
		return nil, fmt.Errorf("encode embed request: %w", err)
	}
	var answer struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := c.call(ctx, http.MethodPost, "/api/embed", body, &answer); err != nil {
		return nil, err
	}
	if len(answer.Embeddings) != len(inputs) {
		return nil, fmt.Errorf("ollama returned %d vectors for %d inputs", len(answer.Embeddings), len(inputs))
	}
	return answer.Embeddings, nil
}

func (c *Client) Digest(ctx context.Context) (string, error) {
	var list modelList
	if err := c.call(ctx, http.MethodGet, "/api/tags", nil, &list); err != nil {
		return "", err
	}
	for _, model := range list.Models {
		if model.Name == c.model {
			return model.Digest, nil
		}
	}
	return "", fmt.Errorf("model %q is not pulled", c.model)
}

func (c *Client) Memory(ctx context.Context) (int64, error) {
	var list modelList
	if err := c.call(ctx, http.MethodGet, "/api/ps", nil, &list); err != nil {
		return 0, err
	}
	for _, model := range list.Models {
		if model.Name == c.model {
			return model.Size, nil
		}
	}
	return 0, fmt.Errorf("model %q is not loaded", c.model)
}

func (c *Client) call(ctx context.Context, method, path string, body []byte, dst any) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, c.url+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("ollama %s: %w", path, err)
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
	if err := sharedjson.DecodeBytes(raw, &dst); err != nil {
		return fmt.Errorf("ollama %s: %w", path, err)
	}
	return nil
}
