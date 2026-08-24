package store

import "errors"
var ErrInvalidReplay = errors.New("invalid replay payload")
type ReplayStore struct{ committed []string }
type ReplayTx struct{ store *ReplayStore }
func (s *ReplayStore) Begin() *ReplayTx { return &ReplayTx{store: s} }
func (tx *ReplayTx) Stage(payload string) error {
	if payload == "bad" { return ErrInvalidReplay }
	tx.store.committed = append(tx.store.committed, payload)
	return nil
}
func (tx *ReplayTx) Commit() error { return nil }
func (tx *ReplayTx) Rollback() {}
func (s *ReplayStore) Count() int { return len(s.committed) }
