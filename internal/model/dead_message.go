package model

import (
	"strings"
	"time"
)

type DeadMessage struct {
	ID         string    `json:"id"`
	QueueID    string    `json:"queue_id"`
	TaskID     string    `json:"task_id"`
	Reason     string    `json:"reason"`
	Payload    string    `json:"payload"`
	EnqueuedAt time.Time `json:"enqueued_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (dm *DeadMessage) Validate() error {
	dm.QueueID = strings.TrimSpace(dm.QueueID)
	if dm.QueueID == "" {
		return NewValidationError("queue_id", "队列ID不能为空")
	}
	dm.TaskID = strings.TrimSpace(dm.TaskID)
	if dm.TaskID == "" {
		return NewValidationError("task_id", "任务ID不能为空")
	}
	dm.Reason = strings.TrimSpace(dm.Reason)
	if dm.Reason == "" {
		return NewValidationError("reason", "死信原因不能为空")
	}
	return nil
}

type DeadMessageFilter struct {
	QueueID string
	Reason  string
}

func (f DeadMessageFilter) Match(dm *DeadMessage) bool {
	if f.QueueID != "" && dm.QueueID != f.QueueID {
		return false
	}
	if f.Reason != "" {
		r := strings.ToLower(strings.TrimSpace(f.Reason))
		if r != "" && !strings.Contains(strings.ToLower(dm.Reason), r) {
			return false
		}
	}
	return true
}
