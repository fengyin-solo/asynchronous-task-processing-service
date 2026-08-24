package cache

import (
	"sync"

	"taskqueue/internal/model"
)

type StatsSnapshotCache struct {
	mu   sync.RWMutex
	item *model.StatsSnapshot
}

// Put 深拷贝后写入缓存，确保缓存快照与调用方持有的原数组互不影响。
func (c *StatsSnapshotCache) Put(snapshot *model.StatsSnapshot) {
	cloned := snapshot.Clone()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.item = cloned
}

// Get 返回缓存快照的深拷贝，调用方修改不会污染已缓存的快照。
func (c *StatsSnapshotCache) Get() *model.StatsSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.item == nil {
		return nil
	}
	return c.item.Clone()
}
