package adapter

import (
	"context"
	"sync"
)

type DeliveryClient interface {
	Send(context.Context, string) error
}

type RecordingDeliveryClient struct {
	mu    sync.Mutex
	calls []string
}

func (c *RecordingDeliveryClient) Send(_ context.Context, taskID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, taskID)
	return nil
}

func (c *RecordingDeliveryClient) Calls() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.calls...)
}
