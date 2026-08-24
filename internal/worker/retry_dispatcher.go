package worker

import (
	"taskqueue/internal/adapter"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
)

func DispatchWithRetry(taskID string, gateway *adapter.ScriptedGateway, receipts *store.DispatchReceipts) error {
	var first error
	for attempt := 0; attempt < 2; attempt++ {
		err := gateway.Send(taskID)
		if first == nil { first = err }
		_ = receipts.Commit(taskID, err)
		if err == nil { return first }
	}
	if first != nil { return first }
	return model.NewDispatchTemporary()
}
