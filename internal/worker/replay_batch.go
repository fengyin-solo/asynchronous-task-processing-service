package worker

import (
	"taskqueue/internal/audit"
	"taskqueue/internal/resource"
	"taskqueue/internal/store"
)
func StageReplayBatch(pool *resource.ReplayPool, tx *store.ReplayTx, log *audit.ReplayAudit, payloads []string) error {
	for _, payload := range payloads {
		release, err := pool.Acquire()
		if err != nil { return err }
		defer release()
		if err := tx.Stage(payload); err != nil { return err }
		log.PublishEarly(payload)
	}
	return nil
}
