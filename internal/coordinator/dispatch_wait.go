// Package coordinator 负责编排分发流程的收尾：worker 真正结束后才能判定完成。
package coordinator

import (
	"context"
	"sync"

	"taskqueue/internal/collector"
	"taskqueue/internal/consumer"
	"taskqueue/internal/producer"
)

// DispatchResult 是一次分发的最终结果。
type DispatchResult struct {
	Items []string
	Err   error
}

// Dispatch 编排一次 producer→consumer→collector 的分发流程。
//
// 收尾顺序保证：错误或取消都会立即让等待结束，worker 真正结束后才能收尾。
// 取消退出时会把 ctx.Err() 作为 Err 返回给等待方。
func Dispatch(ctx context.Context, items []string) DispatchResult {
	// 派生可取消 context：collector 遇到错误后 cancel，让 producer/consumer
	// 的阻塞发送（out <- / results <-）立刻从 ctx.Done() 退出，避免因对端
	// 已退出、无人接收而卡死，进而让 wg.Wait() 能真正返回。
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// errs 带缓冲：保证 producer/consumer 的首个错误一定能非阻塞投递成功，
	// 即使暂时没人接收也不会卡住。
	errs := make(chan error, 1)
	out := make(chan string)
	results := make(chan string)

	var wg sync.WaitGroup

	// producer.Stream 结束（含失败/取消）会 close(out)，进而让 consumer 退出。
	wg.Add(1)
	go func() {
		defer wg.Done()
		producer.Stream(ctx, items, out, errs)
	}()

	// consumer.Consume 结束会 close(results)，进而让 collector 退出。
	wg.Add(1)
	go func() {
		defer wg.Done()
		consumer.Consume(ctx, out, results, errs)
	}()

	// collector 遇到错误/取消立即返回，把首个错误（或取消时的 ctx.Err()）
	// 回传给等待方，不等 worker 全部结束。
	collected, err := collector.Collect(ctx, results, errs)

	// 收尾门槛：worker 真正结束后才能判定完成。
	//   - 错误：cancel 触发 producer/consumer 的阻塞发送立即退出，wg.Wait 等
	//     两者结束后才返回，避免“关闭流程提前说完成”。
	//   - 正常完成：collector 因 results 关闭返回，producer/consumer 此时已退出。
	if err != nil {
		cancel()
	}
	wg.Wait()

	return DispatchResult{Items: collected, Err: err}
}

// WaitForGate 返回一个在 gate 关闭后解除阻塞的 done 通道。
//
// 修复原实现：wg.Add 在 <-gate 之后的 goroutine 里执行，与 wg.Wait() 存在竞争，
// 可能先 Wait 后 Add，导致 done 被提前关闭（“提前说完成”）。这里在 gate 关闭前
// 先 Add(1)，保证 Wait 一定能观察到计数。
func WaitForGate(gate <-chan struct{}) <-chan struct{} {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-gate
	}()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	return done
}
