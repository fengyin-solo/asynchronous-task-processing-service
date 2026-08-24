package model

import (
	"strings"
	"time"
)

const (
	ConsumerStatusOnline  = "online"
	ConsumerStatusOffline = "offline"
)

type Consumer struct {
	ID            string    `json:"id"`
	QueueID       string    `json:"queue_id"`
	Name          string    `json:"name"`
	Concurrency   int       `json:"concurrency"`
	Status        string    `json:"status"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (c *Consumer) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return NewValidationError("name", "消费者名称不能为空")
	}
	if c.Concurrency < 1 {
		c.Concurrency = 1
	}
	if c.Status == "" {
		c.Status = ConsumerStatusOnline
	}
	if c.Status != ConsumerStatusOnline && c.Status != ConsumerStatusOffline {
		return NewValidationError("status", "消费者状态不合法，可选 online/offline")
	}
	return nil
}

func (c *Consumer) CanTransition(to string) bool {
	if c.Status == ConsumerStatusOnline && to == ConsumerStatusOffline {
		return true
	}
	if c.Status == ConsumerStatusOffline && to == ConsumerStatusOnline {
		return true
	}
	return false
}

type ConsumerFilter struct {
	QueueID string
	Status  string
}

func (f ConsumerFilter) Match(c *Consumer) bool {
	if f.QueueID != "" && c.QueueID != f.QueueID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	return true
}
