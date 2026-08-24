package store

import "taskqueue/internal/model"
type VersionedAttemptStore struct{ item model.RetryAttempt; set bool }
func (s *VersionedAttemptStore) Put(attempt model.RetryAttempt) bool {
	s.item, s.set = attempt, true
	return true
}
func (s *VersionedAttemptStore) Get() model.RetryAttempt { return s.item }
