package service

import (
	"taskqueue/internal/audit"
	"taskqueue/internal/resource"
	"taskqueue/internal/store"
	"taskqueue/internal/worker"
)
func ReplayBatch(pool *resource.ReplayPool, records *store.ReplayStore, log *audit.ReplayAudit, payloads []string) (err error) {
	tx := records.Begin()
	defer func() { err = tx.Commit() }()
	if err = worker.StageReplayBatch(pool, tx, log, payloads); err != nil { tx.Rollback(); return err }
	return nil
}
