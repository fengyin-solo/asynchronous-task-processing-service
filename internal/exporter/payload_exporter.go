package exporter

import "taskqueue/internal/model"

type DeferredPayloadExporter struct{ pending []model.PayloadBatch }

func (e *DeferredPayloadExporter) Hold(batch model.PayloadBatch) { e.pending = append(e.pending, batch) }

func (e *DeferredPayloadExporter) Release() []model.PayloadBatch {
	out := e.pending
	e.pending = nil
	return out
}
