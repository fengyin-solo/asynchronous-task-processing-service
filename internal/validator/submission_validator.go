package validator

import (
	"fmt"
	"taskqueue/internal/config"
)
type SubmissionValidator interface { Validate(map[string]string) error }
type RequiredSubmissionValidator struct{ rules map[string]bool }
func NewSubmissionValidator(cfg config.SubmissionRules) SubmissionValidator {
	if len(cfg.Required) == 0 { var empty *RequiredSubmissionValidator; return empty }
	return &RequiredSubmissionValidator{rules: cfg.Required}
}
func (v *RequiredSubmissionValidator) Validate(values map[string]string) error {
	for field, required := range v.rules {
		if required && values[field] == "" { return fmt.Errorf("%s is required", field) }
	}
	return nil
}
