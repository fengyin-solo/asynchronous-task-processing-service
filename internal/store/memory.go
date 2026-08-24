package store

import (
	"sync"

	"taskqueue/internal/model"
)

type MemoryStore struct {
	mu            sync.RWMutex
	queues        map[string]*model.Queue
	tasks         map[string]*model.Task
	consumers     map[string]*model.Consumer
	retryPolicies map[string]*model.RetryPolicy
	deadMessages  map[string]*model.DeadMessage
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		queues:        make(map[string]*model.Queue),
		tasks:         make(map[string]*model.Task),
		consumers:     make(map[string]*model.Consumer),
		retryPolicies: make(map[string]*model.RetryPolicy),
		deadMessages:  make(map[string]*model.DeadMessage),
	}
}

var _ Store = (*MemoryStore)(nil)
