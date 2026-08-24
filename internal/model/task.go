package model

import (
	"strings"
	"time"
)

const (
	TaskStatusPending      = "pending"
	TaskStatusRunning      = "running"
	TaskStatusSucceeded    = "succeeded"
	TaskStatusFailed       = "failed"
	TaskStatusDeadLettered = "deadlettered"
	TaskStatusCancelled    = "cancelled"
)

var taskTransitions = map[string]map[string]bool{
	TaskStatusPending: {
		TaskStatusRunning:   true,
		TaskStatusCancelled: true,
	},
	TaskStatusRunning: {
		TaskStatusSucceeded: true,
		TaskStatusFailed:    true,
	},
	TaskStatusFailed: {
		TaskStatusPending: true,
	},
}

func TaskCanTransition(from, to string) bool {
	if m, ok := taskTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Task struct {
	ID           string     `json:"id"`
	QueueID      string     `json:"queue_id"`
	Payload      string     `json:"payload"`
	Priority     int        `json:"priority"`
	Status       string     `json:"status"`
	AttemptCount int        `json:"attempt_count"`
	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	LastError    string     `json:"last_error"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (t *Task) Validate() error {
	t.QueueID = strings.TrimSpace(t.QueueID)
	if t.QueueID == "" {
		return NewValidationError("queue_id", "队列ID不能为空")
	}
	t.Payload = strings.TrimSpace(t.Payload)
	if t.Payload == "" {
		return NewValidationError("payload", "任务负载不能为空")
	}
	if t.Priority < 1 || t.Priority > 10 {
		return NewValidationError("priority", "优先级必须在 1-10 之间")
	}
	if t.Status == "" {
		t.Status = TaskStatusPending
	}
	if !isValidTaskStatus(t.Status) {
		return NewValidationError("status", "任务状态不合法")
	}
	if t.AttemptCount < 0 {
		return NewValidationError("attempt_count", "尝试次数不能为负数")
	}
	return nil
}

func isValidTaskStatus(s string) bool {
	switch s {
	case TaskStatusPending, TaskStatusRunning, TaskStatusSucceeded, TaskStatusFailed, TaskStatusDeadLettered, TaskStatusCancelled:
		return true
	}
	return false
}

type TaskFilter struct {
	QueueID  string
	Status   string
	Priority int
}

func (f TaskFilter) Match(t *Task) bool {
	if f.QueueID != "" && t.QueueID != f.QueueID {
		return false
	}
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	if f.Priority > 0 && t.Priority != f.Priority {
		return false
	}
	return true
}
