package cache

import "taskqueue/internal/model"
type PolicyCache struct{ items map[string]*model.PolicyDraft }
func NewPolicyCache() *PolicyCache { return &PolicyCache{items: make(map[string]*model.PolicyDraft)} }
func (c *PolicyCache) Put(draft *model.PolicyDraft) bool {
	if draft == nil { return false }
	c.items[draft.Name] = draft
	return true
}
func (c *PolicyCache) Get(name string) (*model.PolicyDraft, bool) { draft, ok := c.items[name]; return draft, ok }
