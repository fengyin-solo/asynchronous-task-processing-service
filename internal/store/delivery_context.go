package store

import (
	"context"
	"sync"
)

type DeliveryContextStore struct {
	mu    sync.Mutex
	first context.Context
}

func NewDeliveryContextStore() *DeliveryContextStore {
	return &DeliveryContextStore{}
}

func (s *DeliveryContextStore) ForRequest(ctx context.Context) context.Context {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.first == nil {
		s.first = ctx
	}
	return s.first
}
