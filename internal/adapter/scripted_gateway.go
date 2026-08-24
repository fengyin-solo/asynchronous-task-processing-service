package adapter

import "fmt"

type ScriptedGateway struct { Results []error; calls int }

func (g *ScriptedGateway) Send(string) error {
	i := g.calls
	g.calls++
	if i < len(g.Results) && g.Results[i] != nil {
		return fmt.Errorf("dispatch failed: %v", g.Results[i])
	}
	return nil
}
func (g *ScriptedGateway) Calls() int { return g.calls }
