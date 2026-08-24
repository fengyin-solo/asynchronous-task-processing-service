package worker

import "taskqueue/internal/model"
func SumAsync(snapshot *model.StatsSnapshot, started chan<- struct{}, proceed <-chan struct{}) <-chan int {
	result := make(chan int, 1)
	go func() {
		close(started)
		<-proceed
		total := 0
		for n := 0; n < 100000; n++ { for _, value := range snapshot.Values { total += value } }
		result <- total
	}()
	return result
}
