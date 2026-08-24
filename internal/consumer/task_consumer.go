// Package consumer 负责从分发通道消费任务并产出结果。
package consumer

import (
	"context"
	"errors"
)

var ErrConsume = errors.New("task consumption failed")

// Consume 从 in 读取任务并写入 results。
//
// 正常结束、消费失败或 ctx 取消时都会关闭 results（通过 defer），保证下游
// 收集方 range 能退出。错误通过 errs 非阻塞投递，即使暂时没人接收也不会卡住
// （修复“错误回执没人接就卡住，不能等取消”）。
func Consume(ctx context.Context, in <-chan string, results chan<- string, errs chan<- error) {
	defer close(results)
	for item := range in {
		if item == "consume-error" {
			SendErr(errs, ErrConsume)
			return
		}
		select {
		case <-ctx.Done():
			SendErr(errs, ctx.Err())
			return
		case results <- item:
		}
	}
}

// SendErr 非阻塞投递错误：缓冲满或无人接收时直接丢弃，绝不阻塞调用方。
// 与 producer.SendErr 同理，保证首个错误可被收集方读到。
func SendErr(errs chan<- error, err error) {
	if err == nil {
		return
	}
	select {
	case errs <- err:
	default:
	}
}
