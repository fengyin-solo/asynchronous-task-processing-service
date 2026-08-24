package adapter

import "sync"

// IdempotentEffect 是幂等外部动作记录器：同一 EffectKey 只执行一次，
// 副作用只发生一次。零值即可直接使用——内部 map 懒初始化，
// 不需要构造函数或显式装配。
type IdempotentEffect struct {
	mu     sync.Mutex
	done   map[string]struct{}
	calls  int
}

// Execute 按 key 去重执行。已执行过的 key 直接返回 true，不再触发动作；
// 仅首次真正执行时 calls 自增。重试沿用第一次的 EffectKey，故副作用只发生一次。
func (e *IdempotentEffect) Execute(key string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.done == nil {
		e.done = make(map[string]struct{})
	}
	if _, ok := e.done[key]; ok {
		return true
	}
	e.done[key] = struct{}{}
	e.calls++
	return true
}

// Calls 返回真正执行外部动作的次数（去重后的次数）。
func (e *IdempotentEffect) Calls() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls
}
