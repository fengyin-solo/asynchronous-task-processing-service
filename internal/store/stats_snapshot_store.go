package store

import (
	"sync"

	"taskqueue/internal/model"
)

type StatsSnapshotStore struct {
	mu     sync.RWMutex
	latest *model.StatsSnapshot
}

// Save 深拷贝后保存，确保保存后的快照与调用方持有的原数组互不影响。
func (s *StatsSnapshotStore) Save(snapshot *model.StatsSnapshot) {
	cloned := snapshot.Clone()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest = cloned
}

// Get 返回最新快照的深拷贝，调用方修改不会污染已保存的快照。
func (s *StatsSnapshotStore) Get() *model.StatsSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.latest == nil {
		return nil
	}
	return s.latest.Clone()
}

// Internal 返回快照的深拷贝，保持与 Get 一致的隔离语义。
func (s *StatsSnapshotStore) Internal() *model.StatsSnapshot {
	return s.Get()
}
