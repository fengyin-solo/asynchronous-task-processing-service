package service

import "taskqueue/internal/model"

type StatsOverview struct {
	QueueCount       int            `json:"queue_count"`
	TaskStatusCounts map[string]int `json:"task_status_counts"`
	DeadMessageCount int            `json:"dead_message_count"`
	OnlineConsumerCount int         `json:"online_consumer_count"`
}

type TasksByPriority struct {
	Priority int `json:"priority"`
	Count    int `json:"count"`
}

func (s *Service) GetStatsOverview() (*StatsOverview, error) {
	queues := s.store.ListQueues()
	tasks := s.store.ListTasks()
	consumers := s.store.ListConsumers()
	deadMessages := s.store.ListDeadMessages()

	statusCounts := map[string]int{
		model.TaskStatusPending:      0,
		model.TaskStatusRunning:      0,
		model.TaskStatusSucceeded:    0,
		model.TaskStatusFailed:       0,
		model.TaskStatusDeadLettered: 0,
		model.TaskStatusCancelled:    0,
	}
	for _, t := range tasks {
		if _, ok := statusCounts[t.Status]; ok {
			statusCounts[t.Status]++
		}
	}

	onlineCount := 0
	for _, c := range consumers {
		if c.Status == model.ConsumerStatusOnline {
			onlineCount++
		}
	}

	return &StatsOverview{
		QueueCount:          len(queues),
		TaskStatusCounts:    statusCounts,
		DeadMessageCount:    len(deadMessages),
		OnlineConsumerCount: onlineCount,
	}, nil
}

func (s *Service) GetTasksByPriority() ([]TasksByPriority, error) {
	tasks := s.store.ListTasks()
	group := make(map[int]int)
	for _, t := range tasks {
		group[t.Priority]++
	}
	result := make([]TasksByPriority, 0, len(group))
	for p, c := range group {
		result = append(result, TasksByPriority{Priority: p, Count: c})
	}
	return result, nil
}
