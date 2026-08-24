package adapter

type IdempotentEffect struct{ calls int }
func (e *IdempotentEffect) Execute(string) bool { e.calls++; return true }
func (e *IdempotentEffect) Calls() int { return e.calls }
