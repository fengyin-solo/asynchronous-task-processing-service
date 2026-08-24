package store

import "taskqueue/internal/model"

// VersionedAttemptStore 是尝试记录的持久层（对应详情视图）。
// 它与 cache（列表视图）共用 model.AcceptAttemptUpdate 守卫，
// 保证两份记录在面对旧轮次延迟回调时行为一致——列表与详情始终对得上。
// 零值不可直接使用，需 NewVersionedAttemptStore 构造。
type VersionedAttemptStore struct {
	item model.RetryAttempt
	set  bool
}

func NewVersionedAttemptStore() *VersionedAttemptStore {
	return &VersionedAttemptStore{}
}

// Put 仅在 model.AcceptAttemptUpdate(stored, incoming) 为真时写入，
// 否则保留既有终态——旧轮次的延迟回调无法把已 succeeded 的记录退回 running。
func (s *VersionedAttemptStore) Put(attempt model.RetryAttempt) bool {
	stored := s.item
	if s.set && !model.AcceptAttemptUpdate(stored, attempt) {
		return false
	}
	s.item, s.set = attempt, true
	return true
}

func (s *VersionedAttemptStore) Get() model.RetryAttempt { return s.item }
