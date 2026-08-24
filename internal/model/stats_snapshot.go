package model

// StatsSnapshot 为某队列保存的一组统计数值快照。
type StatsSnapshot struct {
	QueueID string
	Values  []int
}

// Clone 返回快照的深拷贝，使副本与原数组互不影响。
func (s *StatsSnapshot) Clone() *StatsSnapshot {
	if s == nil {
		return nil
	}
	values := make([]int, len(s.Values))
	copy(values, s.Values)
	return &StatsSnapshot{QueueID: s.QueueID, Values: values}
}
