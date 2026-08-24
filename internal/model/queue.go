package model

import (
	"strings"
	"time"
)

const (
	QueueTypeFIFO     = "fifo"
	QueueTypePriority = "priority"
	QueueTypeDelayed  = "delayed"

	QueueStatusActive = "active"
	QueueStatusPaused = "paused"
)

type Queue struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	MaxRetries int       `json:"max_retries"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (q *Queue) Validate() error {
	q.Name = strings.TrimSpace(q.Name)
	if q.Name == "" {
		return NewValidationError("name", "队列名称不能为空")
	}
	if q.Type == "" {
		return NewValidationError("type", "队列类型不能为空")
	}
	if q.Type != QueueTypeFIFO && q.Type != QueueTypePriority && q.Type != QueueTypeDelayed {
		return NewValidationError("type", "队列类型不合法，可选 fifo/priority/delayed")
	}
	if q.MaxRetries < 0 {
		return NewValidationError("max_retries", "最大重试次数不能为负数")
	}
	if q.Status == "" {
		q.Status = QueueStatusActive
	}
	if q.Status != QueueStatusActive && q.Status != QueueStatusPaused {
		return NewValidationError("status", "队列状态不合法，可选 active/paused")
	}
	return nil
}

func (q *Queue) CanTransition(to string) bool {
	if q.Status == QueueStatusActive && to == QueueStatusPaused {
		return true
	}
	if q.Status == QueueStatusPaused && to == QueueStatusActive {
		return true
	}
	return false
}

type QueueFilter struct {
	Type    string
	Status  string
	Keyword string
}

func (f QueueFilter) Match(q *Queue) bool {
	if f.Type != "" && q.Type != f.Type {
		return false
	}
	if f.Status != "" && q.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(q.Name), k) {
			return false
		}
	}
	return true
}
