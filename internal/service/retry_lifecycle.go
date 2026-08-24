package service

import (
	"taskqueue/internal/adapter"
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
)
type RetryLifecycle struct { Store *store.VersionedAttemptStore; Cache *cache.VersionedAttemptCache; Effect *adapter.IdempotentEffect }
func (s *RetryLifecycle) Publish(attempt model.RetryAttempt) { s.Store.Put(attempt); s.Cache.Put(attempt) }
func (s *RetryLifecycle) RunEffect(attempt model.RetryAttempt) { s.Effect.Execute(attempt.EffectKey) }
