package cache

import "taskqueue/internal/model"
type VersionedAttemptCache struct{ item model.RetryAttempt; set bool }
func (c *VersionedAttemptCache) Put(attempt model.RetryAttempt) bool {
	c.item, c.set = attempt, true
	return true
}
func (c *VersionedAttemptCache) Get() model.RetryAttempt { return c.item }
