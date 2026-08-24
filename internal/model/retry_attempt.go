package model

import "fmt"
type RetryAttempt struct { TaskID, Status, EffectKey string; Version int }
func (a RetryAttempt) NextRetry() RetryAttempt {
	a.Status = "running"
	a.EffectKey = fmt.Sprintf("%s-attempt-%d", a.TaskID, a.Version+1)
	return a
}
