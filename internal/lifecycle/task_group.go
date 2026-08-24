package lifecycle

import (
	"context"
	"sync"
)

// TaskGroup 管理一组派发 goroutine 的生命周期，确保关闭时能等到所有真实任务退出。
type TaskGroup struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewTaskGroup 基于 parent 创建可取消的任务组。
func NewTaskGroup(parent context.Context) *TaskGroup {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	return &TaskGroup{ctx: ctx, cancel: cancel}
}

// Go 启动一个派发 goroutine，传入的是组上下文而非 context.Background()，
// 这样 Shutdown 触发的取消会立即传导给正在运行的 fn，促使其停止派发。
func (g *TaskGroup) Go(fn func(context.Context)) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		fn(g.ctx)
	}()
}

// Shutdown 取消任务组并阻塞等待所有派发 goroutine 真实退出后才返回，
// 避免出现“关闭已返回、worker 仍在运行”的残留状态。
// 返回的 ctx 用于约束最长等待时间，传 nil 表示不设超时，等待到全部退出为止。
func (g *TaskGroup) Shutdown(ctx context.Context) error {
	g.cancel()

	waitDone := make(chan struct{})
	go func() { g.wg.Wait(); close(waitDone) }()

	if ctx == nil {
		<-waitDone
		return nil
	}

	select {
	case <-waitDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
