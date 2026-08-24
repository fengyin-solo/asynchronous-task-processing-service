package worker

import "context"

// Run 从 jobs 通道消费任务并逐个调用 invoke，完成后把 job 写入 results。
// 它全程尊重 ctx：一旦 ctx 被取消（请求返回 / 服务关闭），尚未派发的任务立即停止，
// 进行中的 invoke 不再向 results 写入残留结果。调用方关闭 jobs 后，Run 正常退出。
func Run(ctx context.Context, jobs <-chan string, results chan<- string, invoke func(string)) {
	for {
		select {
		case <-ctx.Done():
			// 上下文已取消：停止派发，避免继续产生调用与残留结果。
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			// 派发前再次确认未取消，避免在取消后仍发起调用。
			select {
			case <-ctx.Done():
				return
			default:
			}
			invoke(job)
			// 结果写入同样需在 ctx 未取消时进行，取消后丢弃结果，避免残留。
			select {
			case <-ctx.Done():
				return
			case results <- job:
			}
		}
	}
}
