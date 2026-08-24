package worker

import "taskqueue/internal/model"

// SumAsync 在后台对快照数值求和。
// 先同步拷贝数值副本，后台循环只读取该副本，避免与调用方对原数组的并发读写冲突。
// 拷贝发生在启动 goroutine 之前，因而在 close(started) 之前完成；
// 调用方收到 started 后再修改原数组也不会影响聚合结果。
func SumAsync(snapshot *model.StatsSnapshot, started chan<- struct{}, proceed <-chan struct{}) <-chan int {
	result := make(chan int, 1)
	values := make([]int, len(snapshot.Values))
	copy(values, snapshot.Values)
	go func() {
		close(started)
		<-proceed
		total := 0
		for n := 0; n < 100000; n++ {
			for _, value := range values {
				total += value
			}
		}
		result <- total
	}()
	return result
}
