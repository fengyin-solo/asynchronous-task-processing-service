package model

import (
	"strings"
	"time"
)

const (
	BackoffTypeFixed       = "fixed"
	BackoffTypeExponential = "exponential"
)

type RetryPolicy struct {
	ID          string    `json:"id"`
	QueueID     string    `json:"queue_id"`
	MaxAttempts int       `json:"max_attempts"`
	BackoffType string    `json:"backoff_type"`
	BackoffMs   int       `json:"backoff_ms"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (rp *RetryPolicy) Validate() error {
	rp.QueueID = strings.TrimSpace(rp.QueueID)
	if rp.QueueID == "" {
		return NewValidationError("queue_id", "队列ID不能为空")
	}
	if rp.MaxAttempts < 1 {
		rp.MaxAttempts = 3
	}
	if rp.BackoffType == "" {
		rp.BackoffType = BackoffTypeFixed
	}
	if rp.BackoffType != BackoffTypeFixed && rp.BackoffType != BackoffTypeExponential {
		return NewValidationError("backoff_type", "退避类型不合法，可选 fixed/exponential")
	}
	if rp.BackoffMs < 0 {
		return NewValidationError("backoff_ms", "退避毫秒数不能为负数")
	}
	return nil
}

type RetryPolicyFilter struct {
	BackoffType string
	Enabled     *bool
}

func (f RetryPolicyFilter) Match(rp *RetryPolicy) bool {
	if f.BackoffType != "" && rp.BackoffType != f.BackoffType {
		return false
	}
	if f.Enabled != nil && rp.Enabled != *f.Enabled {
		return false
	}
	return true
}
