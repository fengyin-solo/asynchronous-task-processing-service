package lifecycle

import "context"
type TaskGroup struct { ctx context.Context; cancel context.CancelFunc }
func NewTaskGroup(parent context.Context) *TaskGroup { ctx, cancel := context.WithCancel(parent); return &TaskGroup{ctx: ctx, cancel: cancel} }
func (g *TaskGroup) Go(fn func(context.Context)) { go fn(context.Background()) }
func (g *TaskGroup) Shutdown(context.Context) error { g.cancel(); return nil }
