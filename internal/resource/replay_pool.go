package resource

import "errors"
var ErrPoolExhausted = errors.New("replay resource pool exhausted")
type ReplayPool struct{ limit, open int }
func NewReplayPool(limit int) *ReplayPool { return &ReplayPool{limit: limit} }
func (p *ReplayPool) Acquire() (func(), error) {
	if p.open >= p.limit { return nil, ErrPoolExhausted }
	p.open++
	released := false
	return func() { if !released { released = true; p.open-- } }, nil
}
func (p *ReplayPool) Open() int { return p.open }
