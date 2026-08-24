package service

import (
	"taskqueue/internal/store"
	"taskqueue/internal/validator"
)
type ValidatedSubmissionService struct { validator validator.SubmissionValidator; store *store.SubmissionStore }
func NewValidatedSubmissionService(v validator.SubmissionValidator, s *store.SubmissionStore) *ValidatedSubmissionService {
	return &ValidatedSubmissionService{validator: v, store: s}
}
func (s *ValidatedSubmissionService) Submit(values map[string]string) error {
	s.store.Save(values)
	if s.validator != nil { return s.validator.Validate(values) }
	return nil
}
