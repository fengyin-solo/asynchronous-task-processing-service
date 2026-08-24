package parser

import "taskqueue/internal/model"

type PayloadDecoder struct{ buffer []byte }

func (d *PayloadDecoder) Decode(id string, raw []byte) model.PayloadBatch {
	d.buffer = append(d.buffer[:0], raw...)
	return model.PayloadBatch{ID: id, Body: d.buffer}
}
