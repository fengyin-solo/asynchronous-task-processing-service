package builder

import "taskqueue/internal/model"
type PolicyBuilder struct{ current *model.PolicyDraft }
func (b *PolicyBuilder) BuildRaw(name string, steps []string) *model.PolicyDraft {
	if b.current == nil { b.current = &model.PolicyDraft{} }
	b.current.Name = name
	for _, step := range steps {
		if step == "panic" { panic("policy step failed") }
		b.current.Steps = append(b.current.Steps, step)
	}
	b.current.Complete = true
	return b.current
}
func (b *PolicyBuilder) Current() *model.PolicyDraft { return b.current }
