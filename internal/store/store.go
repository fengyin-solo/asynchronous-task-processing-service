// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"taskqueue/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Queue
	CreateQueue(q *model.Queue) error
	GetQueue(id string) (*model.Queue, error)
	GetQueueByName(name string) (*model.Queue, error)
	ListQueues() []*model.Queue
	UpdateQueue(q *model.Queue) error
	DeleteQueue(id string) error

	// Task
	CreateTask(t *model.Task) error
	GetTask(id string) (*model.Task, error)
	ListTasks() []*model.Task
	UpdateTask(t *model.Task) error
	DeleteTask(id string) error

	// Consumer
	CreateConsumer(c *model.Consumer) error
	GetConsumer(id string) (*model.Consumer, error)
	GetConsumerByName(name string) (*model.Consumer, error)
	ListConsumers() []*model.Consumer
	UpdateConsumer(c *model.Consumer) error
	DeleteConsumer(id string) error

	// RetryPolicy
	CreateRetryPolicy(rp *model.RetryPolicy) error
	GetRetryPolicy(id string) (*model.RetryPolicy, error)
	GetRetryPolicyByQueueID(queueID string) (*model.RetryPolicy, error)
	ListRetryPolicies() []*model.RetryPolicy
	UpdateRetryPolicy(rp *model.RetryPolicy) error
	DeleteRetryPolicy(id string) error

	// DeadMessage
	CreateDeadMessage(dm *model.DeadMessage) error
	GetDeadMessage(id string) (*model.DeadMessage, error)
	ListDeadMessages() []*model.DeadMessage
	DeleteDeadMessage(id string) error
}
