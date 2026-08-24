package model

import "fmt"

// 尝试状态常量。
const (
	AttemptStatusRunning    = "running"
	AttemptStatusSucceeded  = "succeeded"
	AttemptStatusFailed     = "failed"
	AttemptStatusDeadLetter = "deadlettered"
)

type RetryAttempt struct {
	TaskID    string
	Status    string
	EffectKey string
	Version   int
}

// NextRetry 推进到下一轮：Version 自增、状态回到 running，但外部动作的身份
// (EffectKey) 沿用第一次的取值，不随轮次变化——因此重试不会以新身份再次触发副作用。
func (a RetryAttempt) NextRetry() RetryAttempt {
	next := a
	next.Version = a.Version + 1
	next.Status = AttemptStatusRunning
	if next.EffectKey == "" {
		next.EffectKey = fmt.Sprintf("%s-attempt-1", a.TaskID)
	}
	return next
}

// IsTerminalAttemptStatus 判断尝试状态是否为终态。
func IsTerminalAttemptStatus(status string) bool {
	switch status {
	case AttemptStatusSucceeded, AttemptStatusFailed, AttemptStatusDeadLetter:
		return true
	}
	return false
}

// AcceptAttemptUpdate 判断 incoming 是否可覆盖 stored。
// 规则：终态一旦写入，只允许更高轮次（Version 更大）的合法重试覆盖；
// 同轮次或更低轮次的回调一律拒绝——旧回调不能覆盖新终态（如 succeeded 不得退回 running，
// succeeded 也不得被同轮次的 failed 覆盖）。
// 同轮次非终态之间的推进（running -> failed / succeeded）仍允许。
// store(详情) 与 cache(列表) 共用此判定，保证两份记录始终一致。
func AcceptAttemptUpdate(stored, incoming RetryAttempt) bool {
	// 更高轮次总是可以覆盖（合法的新一轮重试重新进入 running）。
	if incoming.Version > stored.Version {
		return true
	}
	// 已是终态：同轮次或更低轮次的回调一律拒绝。
	if IsTerminalAttemptStatus(stored.Status) {
		return false
	}
	// 同轮次非终态之间的更新允许（running -> failed / succeeded）；
	// 低于当前轮次且当前非终态的旧回调拒绝，避免旧轮次回灌覆盖新轮次的 running。
	return incoming.Version == stored.Version
}
