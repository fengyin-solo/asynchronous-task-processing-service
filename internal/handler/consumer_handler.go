package handler

import (
	"net/http"

	"taskqueue/internal/model"
	"taskqueue/pkg/httpx"
)

func (s *Server) registerConsumerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/consumers", s.createConsumer)
	mux.HandleFunc("GET /api/consumers", s.listConsumers)
	mux.HandleFunc("GET /api/consumers/{id}", s.getConsumer)
	mux.HandleFunc("PUT /api/consumers/{id}", s.updateConsumer)
	mux.HandleFunc("DELETE /api/consumers/{id}", s.deleteConsumer)
	mux.HandleFunc("POST /api/consumers/{id}/heartbeat", s.heartbeatConsumer)
	mux.HandleFunc("POST /api/consumers/{id}/online", s.onlineConsumer)
	mux.HandleFunc("POST /api/consumers/{id}/offline", s.offlineConsumer)
}

type createConsumerRequest struct {
	QueueID     string `json:"queue_id"`
	Name        string `json:"name"`
	Concurrency int    `json:"concurrency"`
	Status      string `json:"status"`
}

func (s *Server) createConsumer(w http.ResponseWriter, r *http.Request) {
	var req createConsumerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateConsumer(model.Consumer{QueueID: req.QueueID, Name: req.Name, Concurrency: req.Concurrency, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listConsumers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConsumerFilter{
		QueueID: r.URL.Query().Get("queue_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListConsumers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConsumer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetConsumer(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateConsumerRequest struct {
	QueueID     string `json:"queue_id"`
	Name        string `json:"name"`
	Concurrency int    `json:"concurrency"`
}

func (s *Server) updateConsumer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateConsumerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateConsumer(id, model.Consumer{QueueID: req.QueueID, Name: req.Name, Concurrency: req.Concurrency})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteConsumer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteConsumer(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) heartbeatConsumer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.HeartbeatConsumer(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) onlineConsumer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.ToggleConsumerOnline(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) offlineConsumer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.ToggleConsumerOffline(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}
