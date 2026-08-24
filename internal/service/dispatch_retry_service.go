package service

import (
	"taskqueue/internal/adapter"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
	"taskqueue/internal/worker"
)

func DeliverWithRetry(taskID string, gateway *adapter.ScriptedGateway, receipts *store.DispatchReceipts) (model.DispatchResult, error) {
	err := worker.DispatchWithRetry(taskID, gateway, receipts)
	if err != nil { return model.DispatchResult{Status: "failed"}, err }
	return model.DispatchResult{Status: "sent"}, nil
}
