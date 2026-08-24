package service

import (
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
)
type StatsSnapshotService struct { store *store.StatsSnapshotStore; cache *cache.StatsSnapshotCache }
func NewStatsSnapshotService(s *store.StatsSnapshotStore, c *cache.StatsSnapshotCache) *StatsSnapshotService { return &StatsSnapshotService{store: s, cache: c} }
func (s *StatsSnapshotService) Publish(snapshot *model.StatsSnapshot) { s.store.Save(snapshot); s.cache.Put(snapshot) }
func (s *StatsSnapshotService) Latest() *model.StatsSnapshot { return s.store.Internal() }
