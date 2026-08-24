package service

import (
	"taskqueue/internal/adapter"
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
)

// RetryLifecycle 协调尝试记录的发布与外部动作执行。
// Store 为详情视图，Cache 为列表视图，两者共用 model.AcceptAttemptUpdate 守卫，
// 使延迟回调无法覆盖新终态、且两份记录始终一致。
// Effect 按 EffectKey 幂等，零值可直接使用。
type RetryLifecycle struct {
	Store  *store.VersionedAttemptStore
	Cache  *cache.VersionedAttemptCache
	Effect *adapter.IdempotentEffect
}

func NewRetryLifecycle() *RetryLifecycle {
	return &RetryLifecycle{
		Store:  store.NewVersionedAttemptStore(),
		Cache:  cache.NewVersionedAttemptCache(),
		Effect: &adapter.IdempotentEffect{},
	}
}

// Publish 同步写入详情与列表视图，任一被守卫拒绝即整体失败，
// 避免出现“列表写了详情没写”或反之的不一致。
func (s *RetryLifecycle) Publish(attempt model.RetryAttempt) bool {
	if !s.Store.Put(attempt) {
		return false
	}
	if !s.Cache.Put(attempt) {
		return false
	}
	return true
}

// RunEffect 以尝试的 EffectKey 幂等执行外部动作。
// EffectKey 跨重试轮次稳定（沿用第一次的身份），故重试不会重复触发副作用。
func (s *RetryLifecycle) RunEffect(attempt model.RetryAttempt) {
	s.Effect.Execute(attempt.EffectKey)
}
