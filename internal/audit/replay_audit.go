package audit

type ReplayAudit struct{ successes []string }
func (a *ReplayAudit) PublishCommitted(payloads []string) { a.successes = append(a.successes, payloads...) }
func (a *ReplayAudit) PublishEarly(payload string) { a.successes = append(a.successes, payload) }
func (a *ReplayAudit) Count() int { return len(a.successes) }
