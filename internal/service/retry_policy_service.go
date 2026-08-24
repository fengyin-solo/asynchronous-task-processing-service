package service

import (
	"sort"
	"time"

	"taskqueue/internal/model"
	"taskqueue/pkg/idgen"
)

func (s *Service) CreateRetryPolicy(input model.RetryPolicy) (*model.RetryPolicy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	rp := &model.RetryPolicy{
		ID:          idgen.Hex(),
		QueueID:     input.QueueID,
		MaxAttempts: input.MaxAttempts,
		BackoffType: input.BackoffType,
		BackoffMs:   input.BackoffMs,
		Enabled:     input.Enabled,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if rp.MaxAttempts < 1 {
		rp.MaxAttempts = 3
	}
	if err := s.store.CreateRetryPolicy(rp); err != nil {
		return nil, err
	}
	return rp, nil
}

func (s *Service) GetRetryPolicy(id string) (*model.RetryPolicy, error) {
	return s.store.GetRetryPolicy(id)
}

func (s *Service) ListRetryPolicies(filter model.RetryPolicyFilter, page, size int) ([]*model.RetryPolicy, int, error) {
	all := s.store.ListRetryPolicies()
	matched := make([]*model.RetryPolicy, 0, len(all))
	for _, rp := range all {
		if filter.Match(rp) {
			matched = append(matched, rp)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.RetryPolicy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRetryPolicy(id string, input model.RetryPolicy) (*model.RetryPolicy, error) {
	rp, err := s.store.GetRetryPolicy(id)
	if err != nil {
		return nil, err
	}
	if input.MaxAttempts > 0 {
		rp.MaxAttempts = input.MaxAttempts
	}
	if input.BackoffType != "" {
		rp.BackoffType = input.BackoffType
	}
	if input.BackoffMs >= 0 {
		rp.BackoffMs = input.BackoffMs
	}
	rp.Enabled = input.Enabled
	rp.UpdatedAt = time.Now().UTC()
	if err := rp.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRetryPolicy(rp); err != nil {
		return nil, err
	}
	return rp, nil
}

func (s *Service) DeleteRetryPolicy(id string) error {
	return s.store.DeleteRetryPolicy(id)
}
