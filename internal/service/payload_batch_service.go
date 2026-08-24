package service

import (
	"taskqueue/internal/cache"
	"taskqueue/internal/exporter"
	"taskqueue/internal/model"
	"taskqueue/internal/parser"
)

type PayloadBatchService struct {
	decoder *parser.PayloadDecoder
	cache *cache.PayloadCache
	exporter *exporter.DeferredPayloadExporter
}

func NewPayloadBatchService(c *cache.PayloadCache, e *exporter.DeferredPayloadExporter) *PayloadBatchService {
	return &PayloadBatchService{decoder: &parser.PayloadDecoder{}, cache: c, exporter: e}
}

func (s *PayloadBatchService) Accept(id string, raw []byte) model.PayloadBatch {
	batch := s.decoder.Decode(id, raw)
	s.cache.Put(batch)
	s.exporter.Hold(batch)
	return batch
}
