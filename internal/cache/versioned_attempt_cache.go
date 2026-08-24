package cache

import "taskqueue/internal/model"

// VersionedAttemptCache 是尝试记录的缓存层（对应列表视图）。
// 它与 store（详情视图）共用 model.AcceptAttemptUpdate 守卫，
// 保证两份记录在面对旧轮次延迟回调时行为一致——列表与详情始终对得上。
// 零值不可直接使用，需 NewVersionedAttemptCache 构造。
type VersionedAttemptCache struct {
	item model.RetryAttempt
	set  bool
}

func NewVersionedAttemptCache() *VersionedAttemptCache {
	return &VersionedAttemptCache{}
}

// Put 仅在 model.AcceptAttemptUpdate(stored, incoming) 为真时写入，
// 否则保留既有终态——旧轮次的延迟回调无法把已 succeeded 的记录退回 running。
func (c *VersionedAttemptCache) Put(attempt model.RetryAttempt) bool {
	stored := c.item
	if c.set && !model.AcceptAttemptUpdate(stored, attempt) {
		return false
	}
	c.item, c.set = attempt, true
	return true
}

func (c *VersionedAttemptCache) Get() model.RetryAttempt { return c.item }
