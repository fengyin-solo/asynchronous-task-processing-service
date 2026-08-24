// Package producer 负责把一批任务送入分发通道。
package producer

import (
	"context"
	"errors"
)

var ErrProduce = errors.New("task production failed")

// Stream 把 items 依次送入 out。
//
// 无论正常结束、生产失败还是 ctx 取消，都会关闭 out，保证下游消费方的 range 能退出
// （修复“生产失败后结果通道一直不结束”）。
//
// 错误通过 errs 非阻塞投递（errs 应带缓冲）：即使暂时没人接收也不会卡住
// （修复“错误回执没人接就卡住，不能等取消”），首个错误由收集方读取。
func Stream(ctx context.Context, items []string, out chan<- string, errs chan<- error) {
	defer close(out)
	for _, item := range items {
		if item == "produce-error" {
			SendErr(errs, ErrProduce)
			return
		}
		select {
		case <-ctx.Done():
			SendErr(errs, ctx.Err())
			return
		case out <- item:
		}
	}
}

// SendErr 非阻塞投递错误：缓冲满或无人接收时直接丢弃，绝不阻塞调用方。
// 配合带缓冲的 errs，可保证首个错误一定能被收集方读到。
func SendErr(errs chan<- error, err error) {
	if err == nil {
		return
	}
	select {
	case errs <- err:
	default:
	}
}
