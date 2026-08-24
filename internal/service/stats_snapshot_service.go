package service

import (
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
)

type StatsSnapshotService struct {
	store *store.StatsSnapshotStore
	cache *cache.StatsSnapshotCache
}

func NewStatsSnapshotService(s *store.StatsSnapshotStore, c *cache.StatsSnapshotCache) *StatsSnapshotService {
	return &StatsSnapshotService{store: s, cache: c}
}

// Publish 保存快照并刷新缓存。store 与 cache 内部均会深拷贝，
// 因此保存后的快照与调用方持有的原数组互不影响。
func (s *StatsSnapshotService) Publish(snapshot *model.StatsSnapshot) {
	s.store.Save(snapshot)
	s.cache.Put(snapshot)
}

// Latest 返回最新快照的深拷贝，多次取值互不污染。
func (s *StatsSnapshotService) Latest() *model.StatsSnapshot {
	return s.store.Internal()
}
