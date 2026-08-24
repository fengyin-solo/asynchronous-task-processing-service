package service

import (
	"sort"
	"time"

	"taskqueue/internal/model"
	"taskqueue/pkg/idgen"
)

func (s *Service) CreateConsumer(input model.Consumer) (*model.Consumer, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	c := &model.Consumer{
		ID:            idgen.Hex(),
		QueueID:       input.QueueID,
		Name:          input.Name,
		Concurrency:   input.Concurrency,
		Status:        input.Status,
		LastHeartbeat: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if c.Concurrency < 1 {
		c.Concurrency = 1
	}
	if err := s.store.CreateConsumer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetConsumer(id string) (*model.Consumer, error) {
	return s.store.GetConsumer(id)
}

func (s *Service) ListConsumers(filter model.ConsumerFilter, page, size int) ([]*model.Consumer, int, error) {
	all := s.store.ListConsumers()
	matched := make([]*model.Consumer, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Consumer{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateConsumer(id string, input model.Consumer) (*model.Consumer, error) {
	c, err := s.store.GetConsumer(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		c.Name = input.Name
	}
	if input.Concurrency > 0 {
		c.Concurrency = input.Concurrency
	}
	if input.QueueID != "" {
		c.QueueID = input.QueueID
	}
	c.UpdatedAt = time.Now().UTC()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateConsumer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteConsumer(id string) error {
	return s.store.DeleteConsumer(id)
}

func (s *Service) HeartbeatConsumer(id string) (*model.Consumer, error) {
	c, err := s.store.GetConsumer(id)
	if err != nil {
		return nil, err
	}
	c.LastHeartbeat = time.Now().UTC()
	c.UpdatedAt = c.LastHeartbeat
	if err := s.store.UpdateConsumer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) ToggleConsumerOnline(id string) (*model.Consumer, error) {
	c, err := s.store.GetConsumer(id)
	if err != nil {
		return nil, err
	}
	if !c.CanTransition(model.ConsumerStatusOnline) {
		return nil, model.NewValidationError("status", "消费者当前状态无法上线")
	}
	c.Status = model.ConsumerStatusOnline
	c.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateConsumer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) ToggleConsumerOffline(id string) (*model.Consumer, error) {
	c, err := s.store.GetConsumer(id)
	if err != nil {
		return nil, err
	}
	if !c.CanTransition(model.ConsumerStatusOffline) {
		return nil, model.NewValidationError("status", "消费者当前状态无法下线")
	}
	c.Status = model.ConsumerStatusOffline
	c.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateConsumer(c); err != nil {
		return nil, err
	}
	return c, nil
}
