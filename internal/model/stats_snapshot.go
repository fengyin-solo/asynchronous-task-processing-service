package model

type StatsSnapshot struct { QueueID string; Values []int }
func (s *StatsSnapshot) Clone() *StatsSnapshot { return s }
