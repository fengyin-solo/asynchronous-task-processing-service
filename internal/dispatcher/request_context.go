package dispatcher

import "context"

// RequestContext 将请求的生命周期绑定到派发上下文，使客户端取消（请求返回、
// 连接断开）能够沿 context 链路传递给 worker/scheduler，从而立即停止派发与残留写入。
func RequestContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
