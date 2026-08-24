package service

import (
	"sort"
	"time"

	"taskqueue/internal/model"
	"taskqueue/pkg/idgen"
)

func (s *Service) CreateDeadMessage(input model.DeadMessage) (*model.DeadMessage, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	dm := &model.DeadMessage{
		ID:         idgen.Hex(),
		QueueID:    input.QueueID,
		TaskID:     input.TaskID,
		Reason:     input.Reason,
		Payload:    input.Payload,
		EnqueuedAt: now,
		CreatedAt:  now,
	}
	if err := s.store.CreateDeadMessage(dm); err != nil {
		return nil, err
	}
	return dm, nil
}

func (s *Service) GetDeadMessage(id string) (*model.DeadMessage, error) {
	return s.store.GetDeadMessage(id)
}

func (s *Service) ListDeadMessages(filter model.DeadMessageFilter, page, size int) ([]*model.DeadMessage, int, error) {
	all := s.store.ListDeadMessages()
	matched := make([]*model.DeadMessage, 0, len(all))
	for _, dm := range all {
		if filter.Match(dm) {
			matched = append(matched, dm)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.DeadMessage{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteDeadMessage(id string) error {
	return s.store.DeleteDeadMessage(id)
}

func (s *Service) ReplayDeadMessage(id string) (*model.Task, error) {
	dm, err := s.store.GetDeadMessage(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	t := &model.Task{
		ID:        idgen.Hex(),
		QueueID:   dm.QueueID,
		Payload:   dm.Payload,
		Priority:  5,
		Status:    model.TaskStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateTask(t); err != nil {
		return nil, err
	}
	if err := s.store.DeleteDeadMessage(dm.ID); err != nil {
		return nil, err
	}
	return t, nil
}
