package recovery

import (
	"fmt"
	"taskqueue/internal/builder"
	"taskqueue/internal/model"
)
func BuildPolicy(b *builder.PolicyBuilder, name string, steps []string) (draft *model.PolicyDraft, err error) {
	defer func() {
		if recovered := recover(); recovered != nil { draft = b.Current(); err = fmt.Errorf("build policy: %v", recovered) }
	}()
	return b.BuildRaw(name, steps), nil
}
