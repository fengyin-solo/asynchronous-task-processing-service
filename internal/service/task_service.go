package service

import (
	"sort"
	"time"

	"taskqueue/internal/model"
	"taskqueue/internal/store"
	"taskqueue/pkg/idgen"
)

func (s *Service) CreateTask(input model.Task) (*model.Task, error) {
	if input.Priority == 0 {
		input.Priority = 5
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetQueue(input.QueueID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("queue_id", "关联队列不存在")
		}
		return nil, err
	}
	now := time.Now().UTC()
	t := &model.Task{
		ID:           idgen.Hex(),
		QueueID:      input.QueueID,
		Payload:      input.Payload,
		Priority:     input.Priority,
		Status:       model.TaskStatusPending,
		AttemptCount: 0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if t.Priority == 0 {
		t.Priority = 5
	}
	if input.ScheduledAt != nil {
		t.ScheduledAt = input.ScheduledAt
	}
	if err := s.store.CreateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) GetTask(id string) (*model.Task, error) {
	return s.store.GetTask(id)
}

func (s *Service) ListTasks(filter model.TaskFilter, page, size int) ([]*model.Task, int, error) {
	all := s.store.ListTasks()
	matched := make([]*model.Task, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Priority != matched[j].Priority {
			return matched[i].Priority > matched[j].Priority
		}
		return matched[i].CreatedAt.Before(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Task{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateTask(id string, input model.Task) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if input.Payload != "" {
		t.Payload = input.Payload
	}
	if input.Priority > 0 {
		t.Priority = input.Priority
	}
	if input.ScheduledAt != nil {
		t.ScheduledAt = input.ScheduledAt
	}
	t.UpdatedAt = time.Now().UTC()
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteTask(id string) error {
	return s.store.DeleteTask(id)
}

func (s *Service) ClaimTask(queueID string) (*model.Task, error) {
	all := s.store.ListTasks()
	var candidates []*model.Task
	for _, t := range all {
		if t.QueueID == queueID && t.Status == model.TaskStatusPending {
			candidates = append(candidates, t)
		}
	}
	if len(candidates) == 0 {
		return nil, store.ErrNotFound
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority > candidates[j].Priority
		}
		return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
	})
	t := candidates[0]
	if !model.TaskCanTransition(t.Status, model.TaskStatusRunning) {
		return nil, model.NewValidationError("status", "任务状态不允许领取")
	}
	t.Status = model.TaskStatusRunning
	t.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) MarkTaskSuccess(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.TaskCanTransition(t.Status, model.TaskStatusSucceeded) {
		return nil, model.NewValidationError("status", "任务当前状态无法标记为成功")
	}
	t.Status = model.TaskStatusSucceeded
	t.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) MarkTaskFailed(id string, lastError string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.TaskCanTransition(t.Status, model.TaskStatusFailed) {
		return nil, model.NewValidationError("status", "任务当前状态无法标记为失败")
	}
	t.Status = model.TaskStatusFailed
	t.AttemptCount++
	t.LastError = lastError
	t.UpdatedAt = time.Now().UTC()

	q, err := s.store.GetQueue(t.QueueID)
	if err != nil {
		return nil, err
	}
	maxRetries := q.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}
	if t.AttemptCount >= maxRetries {
		t.Status = model.TaskStatusDeadLettered
		dm := &model.DeadMessage{
			ID:         idgen.Hex(),
			QueueID:    t.QueueID,
			TaskID:     t.ID,
			Reason:     lastError,
			Payload:    t.Payload,
			EnqueuedAt: t.CreatedAt,
			CreatedAt:  time.Now().UTC(),
		}
		if err := s.store.CreateDeadMessage(dm); err != nil {
			return nil, err
		}
	}
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) RetryTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.TaskCanTransition(t.Status, model.TaskStatusPending) {
		return nil, model.NewValidationError("status", "任务当前状态无法重试")
	}
	t.Status = model.TaskStatusPending
	t.LastError = ""
	t.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}
