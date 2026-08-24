package store

type SubmissionStore struct{ tasks []map[string]string }
func (s *SubmissionStore) Save(values map[string]string) { s.tasks = append(s.tasks, values) }
func (s *SubmissionStore) Count() int { return len(s.tasks) }
