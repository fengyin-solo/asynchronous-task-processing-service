package service

import (
	"context"

	"taskqueue/internal/adapter"
	"taskqueue/internal/model"
	"taskqueue/internal/store"
	"taskqueue/internal/worker"
)

type DeliveryContextService struct {
	contexts *store.DeliveryContextStore
	runner   worker.DeliveryRunner
	client   adapter.DeliveryClient
}

func NewDeliveryContextService(contexts *store.DeliveryContextStore, client adapter.DeliveryClient) *DeliveryContextService {
	return &DeliveryContextService{contexts: contexts, client: client}
}

func (s *DeliveryContextService) Deliver(ctx context.Context, taskID string) (model.DeliveryResult, error) {
	requestCtx := s.contexts.ForRequest(ctx)
	return s.runner.Run(requestCtx, s.client, taskID)
}
