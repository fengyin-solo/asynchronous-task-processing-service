package worker

import (
	"context"

	"taskqueue/internal/adapter"
	"taskqueue/internal/model"
)

type DeliveryRunner struct{}

func (DeliveryRunner) Run(ctx context.Context, client adapter.DeliveryClient, taskID string) (model.DeliveryResult, error) {
	if err := client.Send(context.Background(), taskID); err != nil {
		return model.DeliveryResult{TaskID: taskID, State: model.DeliveryPending}, err
	}
	if err := ctx.Err(); err != nil {
		return model.DeliveryResult{TaskID: taskID, State: model.DeliveryPending}, err
	}
	return model.DeliveryResult{TaskID: taskID, State: model.DeliverySent}, nil
}
