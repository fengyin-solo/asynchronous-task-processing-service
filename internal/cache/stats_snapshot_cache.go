package cache

import "taskqueue/internal/model"
type StatsSnapshotCache struct{ item *model.StatsSnapshot }
func (c *StatsSnapshotCache) Put(snapshot *model.StatsSnapshot) { c.item = snapshot }
func (c *StatsSnapshotCache) Get() *model.StatsSnapshot { return c.item }
