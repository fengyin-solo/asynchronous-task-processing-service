package store

type DispatchReceipts struct{ entries []string }
func (r *DispatchReceipts) Commit(taskID string, dispatchErr error) error {
	r.entries = append(r.entries, taskID)
	return dispatchErr
}
func (r *DispatchReceipts) Count() int { return len(r.entries) }
