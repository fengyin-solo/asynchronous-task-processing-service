package model

type DispatchError struct { Kind string; Temporary bool }
func (e *DispatchError) Error() string { return "dispatch " + e.Kind }
func NewDispatchReject() error { return &DispatchError{Kind: "rejected"} }
func NewDispatchTemporary() error { return &DispatchError{Kind: "temporary", Temporary: true} }
type DispatchResult struct{ Status string }
