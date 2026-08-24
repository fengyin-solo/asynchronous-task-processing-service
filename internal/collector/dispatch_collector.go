// Package collector 负责从结果通道收集产出，并第一时间把错误/取消回传给等待方。
package collector

import (
	"context"
)

// Collect 从 results 收集产出，同时监听 ctx 与 errs。
//
// 任何一条错误/取消都会立即返回（修复“等待方收不到错误，取消也退不出”），把
// 第一个错误作为 err 回传给等待方；取消时回传 ctx.Err()（修复“取消退出时还要把
// 取消错误返回给等待方”）。results 关闭且无错误时返回收集到的结果。
//
// 关键点1：results 关闭后仍可能 errs 里有未取走的错误（如 consumer 先 SendErr
// 再 close(results)）。若此时直接返回 nil，会让 Dispatch 误判无错误而不 cancel，
// 导致 producer 阻塞在无人接收的发送上、wg.Wait 永不返回。因此 results 关闭时
// 必须先把 errs 排空：有错就回传错，确实无错才返回 nil。
//
// 关键点2：ctx 取消发生在 results 关闭之后时，多路 select 会随机命中“results
// 已关闭”分支从而吞掉取消信号。因此每次取到结果后、以及 results 关闭时，都先
// 处理一次 ctx 取消：取消永远优先于“正常完成”。
func Collect(ctx context.Context, results <-chan string, errs <-chan error) ([]string, error) {
	var collected []string
	for {
		select {
		case <-ctx.Done():
			return collected, ctx.Err()
		case err, ok := <-errs:
			if !ok {
				// errs 已关闭且无错误：仅消费 results。
				errs = nil
				continue
			}
			return collected, err
		case item, ok := <-results:
			if !ok {
				// results 已关闭：先把 errs 中可能残留的首个错误带回，
				// 避免 Dispatch 漏掉错误而不 cancel，进而卡住 producer。
				if err := drainErr(errs); err != nil {
					return collected, err
				}
				// errs 无错误：若 ctx 已取消，仍要回传取消错误，
				// 否则 Dispatch 漏掉取消而不 cancel，会卡住还在发送的 worker。
				return collected, ctxErrIfDone(ctx)
			}
			collected = append(collected, item)
			// 收到一个结果后，若 ctx 恰好在此期间被取消，下一轮 select 可能
			// 仍命中 results 分支而吞掉取消；这里优先处理取消，保证取消立即生效。
			if err := ctxErrIfDone(ctx); err != nil {
				return collected, err
			}
		}
	}
}

// drainErr 非阻塞地取走 errs 中的首个错误；无错误时返回 nil。
func drainErr(errs <-chan error) error {
	if errs == nil {
		return nil
	}
	select {
	case err := <-errs:
		return err
	default:
		return nil
	}
}

// ctxErrIfDone 在 ctx 已取消时返回其错误，否则返回 nil。
func ctxErrIfDone(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
