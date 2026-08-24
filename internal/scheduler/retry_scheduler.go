package scheduler

import "context"

// Run 按 ticks 驱动重试调度。它全程尊重 ctx：在 started 信号发出后，每次 tick
// 都先确认 ctx 未被取消才执行 invoke；ctx 一旦取消（请求返回 / 服务关闭）立即停止派发。
func Run(ctx context.Context, ticks <-chan struct{}, started chan<- struct{}, invoke func()) {
	close(started)
	for {
		select {
		case <-ctx.Done():
			// 上下文已取消：停止后续重试派发，调用数不再增长。
			return
		case _, ok := <-ticks:
			if !ok {
				return
			}
			// 执行前再次确认未取消，避免取消后仍发起调用。
			select {
			case <-ctx.Done():
				return
			default:
			}
			invoke()
		}
	}
}
