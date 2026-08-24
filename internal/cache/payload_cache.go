package cache

import "taskqueue/internal/model"

type PayloadCache struct{ items map[string]model.PayloadBatch }

func NewPayloadCache() *PayloadCache { return &PayloadCache{items: make(map[string]model.PayloadBatch)} }

func (c *PayloadCache) Put(batch model.PayloadBatch) { c.items[batch.ID] = batch }

func (c *PayloadCache) Get(id string) model.PayloadBatch { return c.items[id] }
