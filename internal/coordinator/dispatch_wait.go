package coordinator

import "sync"
func WaitForGate(gate <-chan struct{}) <-chan struct{} {
	var wg sync.WaitGroup
	go func() { <-gate; wg.Add(1); defer wg.Done() }()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	return done
}
