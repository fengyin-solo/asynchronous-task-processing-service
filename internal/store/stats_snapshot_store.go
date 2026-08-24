package store

import "taskqueue/internal/model"
type StatsSnapshotStore struct{ latest *model.StatsSnapshot }
func (s *StatsSnapshotStore) Save(snapshot *model.StatsSnapshot) { s.latest = snapshot }
func (s *StatsSnapshotStore) Get() *model.StatsSnapshot { return s.latest }
func (s *StatsSnapshotStore) Internal() *model.StatsSnapshot { return s.latest }
