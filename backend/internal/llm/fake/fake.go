package fake

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"legnaris/backend/internal/llm"
)

type Step struct {
	Response llm.Response
	Err      error
}

type Client struct {
	mu       sync.Mutex
	steps    []Step
	requests []llm.Request
}

var _ llm.Client = (*Client)(nil)

func New(steps ...Step) *Client {
	return &Client{steps: slices.Clone(steps)}
}

func (c *Client) Generate(_ context.Context, req llm.Request) (llm.Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := req.Validate(); err != nil {
		return llm.Response{}, err
	}
	c.requests = append(c.requests, req)
	if len(c.steps) == 0 {
		return llm.Response{}, fmt.Errorf("%w: fake client has no scripted step left", llm.ErrPermanent)
	}
	step := c.steps[0]
	c.steps = c.steps[1:]
	return step.Response, step.Err
}

func (c *Client) Requests() []llm.Request {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.requests)
}
