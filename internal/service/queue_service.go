package service

import (
	"sort"
	"time"

	"taskqueue/internal/model"
	"taskqueue/pkg/idgen"
)

func (s *Service) CreateQueue(input model.Queue) (*model.Queue, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	q := &model.Queue{
		ID:         idgen.Hex(),
		Name:       input.Name,
		Type:       input.Type,
		MaxRetries: input.MaxRetries,
		Status:     input.Status,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if q.MaxRetries == 0 {
		q.MaxRetries = 3
	}
	if err := s.store.CreateQueue(q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *Service) GetQueue(id string) (*model.Queue, error) {
	return s.store.GetQueue(id)
}

func (s *Service) ListQueues(filter model.QueueFilter, page, size int) ([]*model.Queue, int, error) {
	all := s.store.ListQueues()
	matched := make([]*model.Queue, 0, len(all))
	for _, q := range all {
		if filter.Match(q) {
			matched = append(matched, q)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Queue{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateQueue(id string, input model.Queue) (*model.Queue, error) {
	q, err := s.store.GetQueue(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		q.Name = input.Name
	}
	if input.Type != "" {
		q.Type = input.Type
	}
	if input.MaxRetries > 0 {
		q.MaxRetries = input.MaxRetries
	}
	if input.Status != "" {
		q.Status = input.Status
	}
	q.UpdatedAt = time.Now().UTC()
	if err := q.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateQueue(q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *Service) DeleteQueue(id string) error {
	return s.store.DeleteQueue(id)
}

func (s *Service) PauseQueue(id string) (*model.Queue, error) {
	q, err := s.store.GetQueue(id)
	if err != nil {
		return nil, err
	}
	if !q.CanTransition(model.QueueStatusPaused) {
		return nil, model.NewValidationError("status", "队列当前状态无法暂停")
	}
	q.Status = model.QueueStatusPaused
	q.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateQueue(q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *Service) ResumeQueue(id string) (*model.Queue, error) {
	q, err := s.store.GetQueue(id)
	if err != nil {
		return nil, err
	}
	if !q.CanTransition(model.QueueStatusActive) {
		return nil, model.NewValidationError("status", "队列当前状态无法恢复")
	}
	q.Status = model.QueueStatusActive
	q.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateQueue(q); err != nil {
		return nil, err
	}
	return q, nil
}
