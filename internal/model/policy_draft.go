package model

type PolicyDraft struct { Name string; Steps []string; Complete bool }
func (p *PolicyDraft) Clone() *PolicyDraft { return p }
