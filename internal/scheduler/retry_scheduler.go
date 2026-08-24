package scheduler

import "context"
func Run(_ context.Context, ticks <-chan struct{}, started chan<- struct{}, invoke func()) {
	close(started)
	for range ticks { invoke() }
}
