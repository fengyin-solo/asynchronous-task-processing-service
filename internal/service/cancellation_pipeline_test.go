package service_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
	"taskqueue/internal/dispatcher"
	"taskqueue/internal/lifecycle"
	"taskqueue/internal/scheduler"
	"taskqueue/internal/worker"
)
func TestCancellationStopsRetriesResultsAndShutdownWaits(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background()); cancel()
	if err := dispatcher.RequestContext(cancelled).Err(); !errors.Is(err, context.Canceled) { t.Errorf("dispatcher lost cancelled request: %v", err) }

	jobs := make(chan string, 1); jobs <- "late-job"; close(jobs); results := make(chan string, 1); var workerCalls int32
	worker.Run(cancelled, jobs, results, func(string) { atomic.AddInt32(&workerCalls, 1) })
	if workerCalls != 0 { t.Errorf("cancelled worker made %d downstream calls, want 0", workerCalls) }
	select { case result := <-results: t.Errorf("cancelled worker emitted residual result %q", result); default: }

	ctx, stop := context.WithCancel(context.Background()); ticks := make(chan struct{}); started := make(chan struct{}); schedulerDone := make(chan struct{}); var retries int32
	go func() { scheduler.Run(ctx, ticks, started, func() { atomic.AddInt32(&retries, 1) }); close(schedulerDone) }(); <-started; stop()
	select { case <-schedulerDone: case <-time.After(50 * time.Millisecond): t.Errorf("retry scheduler stayed alive after cancellation"); ticks <- struct{}{}; close(ticks); <-schedulerDone }
	if retries != 0 { t.Errorf("retry count grew to %d after cancellation", retries) }

	group := lifecycle.NewTaskGroup(context.Background()); release := make(chan struct{}); stopped := make(chan struct{})
	group.Go(func(ctx context.Context) { select { case <-ctx.Done(): case <-release: }; close(stopped) })
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 100*time.Millisecond); defer shutdownCancel()
	if err := group.Shutdown(shutdownCtx); err != nil { t.Errorf("shutdown returned %v", err) }
	select { case <-stopped: default: t.Errorf("shutdown returned before worker stopped"); close(release); <-stopped }
}
