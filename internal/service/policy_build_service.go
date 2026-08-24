package service

import (
	"taskqueue/internal/builder"
	"taskqueue/internal/cache"
	"taskqueue/internal/model"
	buildrecovery "taskqueue/internal/recovery"
)
type PolicyBuildService struct { builder *builder.PolicyBuilder; cache *cache.PolicyCache }
func NewPolicyBuildService(c *cache.PolicyCache) *PolicyBuildService { return &PolicyBuildService{builder: &builder.PolicyBuilder{}, cache: c} }
func (s *PolicyBuildService) Create(name string, steps []string) error {
	draft, err := buildrecovery.BuildPolicy(s.builder, name, steps)
	s.cache.Put(draft)
	return err
}
func (s *PolicyBuildService) Lookup(name string) (*model.PolicyDraft, bool) { return s.cache.Get(name) }
