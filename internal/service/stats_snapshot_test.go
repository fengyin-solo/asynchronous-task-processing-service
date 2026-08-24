package service_test

import (
	"testing"
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	"taskqueue/internal/service"
	"taskqueue/internal/store"
	"taskqueue/internal/worker"
)
func TestStatsSnapshotsRemainIsolatedDuringAggregation(t *testing.T) {
	original := &model.StatsSnapshot{QueueID: "queue-a", Values: []int{1, 2}}
	clone := original.Clone(); original.Values[0] = 9
	if clone.Values[0] != 1 { t.Errorf("model clone changed with source: %v", clone.Values) }

	st := &store.StatsSnapshotStore{}; input := &model.StatsSnapshot{Values: []int{3, 4}}; st.Save(input); input.Values[0] = 8
	if got := st.Get(); got.Values[0] != 3 { t.Errorf("store retained caller slice: %v", got.Values) }
	got := st.Get(); got.Values[0] = 7
	if again := st.Get(); again.Values[0] != 3 { t.Errorf("store exposed internal slice: %v", again.Values) }

	c := &cache.StatsSnapshotCache{}; cachedInput := &model.StatsSnapshot{Values: []int{5, 6}}; c.Put(cachedInput); cachedInput.Values[0] = 0
	if cached := c.Get(); cached.Values[0] != 5 { t.Errorf("cache retained caller slice: %v", cached.Values) }

	svcStore := &store.StatsSnapshotStore{}; svc := service.NewStatsSnapshotService(svcStore, &cache.StatsSnapshotCache{})
	svc.Publish(&model.StatsSnapshot{Values: []int{11, 12}}); latest := svc.Latest(); latest.Values[0] = 99
	if next := svc.Latest(); next.Values[0] != 11 { t.Errorf("service exposed stored snapshot: %v", next.Values) }

	shared := &model.StatsSnapshot{Values: []int{1, 2, 3, 4}}; started := make(chan struct{}); proceed := make(chan struct{})
	result := worker.SumAsync(shared, started, proceed); <-started
	shared.Values[0] = 9
	close(proceed)
	for i := 0; i < 100000; i++ { shared.Values[0] = i }
	if total := <-result; total != 1000000 { t.Errorf("async aggregate used mutable caller values: %d", total) }
}
