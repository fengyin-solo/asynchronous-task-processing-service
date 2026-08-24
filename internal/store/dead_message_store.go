package store

import "taskqueue/internal/model"

func (s *MemoryStore) CreateDeadMessage(dm *model.DeadMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deadMessages[dm.ID] = dm
	return nil
}

func (s *MemoryStore) GetDeadMessage(id string) (*model.DeadMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dm, ok := s.deadMessages[id]
	if !ok {
		return nil, ErrNotFound
	}
	return dm, nil
}

func (s *MemoryStore) ListDeadMessages() []*model.DeadMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DeadMessage, 0, len(s.deadMessages))
	for _, dm := range s.deadMessages {
		list = append(list, dm)
	}
	return list
}

func (s *MemoryStore) DeleteDeadMessage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.deadMessages[id]; !ok {
		return ErrNotFound
	}
	delete(s.deadMessages, id)
	return nil
}
