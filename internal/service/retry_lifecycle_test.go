package service_test

import (
	"reflect"
	"taskqueue/internal/adapter"
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	"taskqueue/internal/service"
	"taskqueue/internal/store"
	"testing"
)

func getAttempt(getter any) model.RetryAttempt {
	values := reflect.ValueOf(getter).Call(nil)
	return values[0].Interface().(model.RetryAttempt)
}

func TestRetrySuccessRejectsStaleCallbackAndDuplicateEffect(t *testing.T) {
	first := model.RetryAttempt{TaskID: "task-a", Status: "failed", EffectKey: "delivery/task-a", Version: 1}
	retry := first.NextRetry()
	if retry.Version != 2 || retry.EffectKey != first.EffectKey {
		t.Errorf("retry identity/version = %q/%d, want stable key and version 2", retry.EffectKey, retry.Version)
	}

	records := &store.VersionedAttemptStore{}
	records.Put(model.RetryAttempt{Status: "succeeded", Version: 2})
	records.Put(model.RetryAttempt{Status: "running", Version: 1})
	if got := getAttempt(records.Get); got.Status != "succeeded" {
		t.Errorf("store accepted stale callback: %#v", got)
	}

	statusCache := &cache.VersionedAttemptCache{}
	statusCache.Put(model.RetryAttempt{Status: "succeeded", Version: 2})
	statusCache.Put(model.RetryAttempt{Status: "running", Version: 1})
	if got := getAttempt(statusCache.Get); got.Status != "succeeded" {
		t.Errorf("cache accepted stale callback: %#v", got)
	}

	lifecycle := &service.RetryLifecycle{Store: &store.VersionedAttemptStore{}, Cache: &cache.VersionedAttemptCache{}, Effect: &adapter.IdempotentEffect{}}
	lifecycle.RunEffect(first)
	lifecycle.RunEffect(retry)
	succeeded := retry
	succeeded.Status = "succeeded"
	lifecycle.Publish(succeeded)
	delayed := first
	delayed.Status = "running"
	lifecycle.Publish(delayed)
	if lifecycle.Effect.Calls() != 1 {
		t.Errorf("replay effect executed %d times, want 1", lifecycle.Effect.Calls())
	}
	if getAttempt(lifecycle.Store.Get).Status != "succeeded" || getAttempt(lifecycle.Cache.Get).Status != "succeeded" {
		t.Errorf("successful retry regressed after delayed callback")
	}
}
