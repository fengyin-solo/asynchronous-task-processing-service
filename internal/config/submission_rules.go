package config

type SubmissionRules struct{ Required map[string]bool }
func LoadSubmissionRules(values map[string]bool) SubmissionRules { return SubmissionRules{Required: values} }
