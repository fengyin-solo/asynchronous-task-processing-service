package handler

import (
	"net/http"

	"taskqueue/internal/model"
	"taskqueue/pkg/httpx"
)

func (s *Server) registerDeadMessageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/dead-messages", s.createDeadMessage)
	mux.HandleFunc("GET /api/dead-messages", s.listDeadMessages)
	mux.HandleFunc("GET /api/dead-messages/{id}", s.getDeadMessage)
	mux.HandleFunc("DELETE /api/dead-messages/{id}", s.deleteDeadMessage)
	mux.HandleFunc("POST /api/dead-messages/{id}/replay", s.replayDeadMessage)
}

type createDeadMessageRequest struct {
	QueueID string `json:"queue_id"`
	TaskID  string `json:"task_id"`
	Reason  string `json:"reason"`
	Payload string `json:"payload"`
}

func (s *Server) createDeadMessage(w http.ResponseWriter, r *http.Request) {
	var req createDeadMessageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	dm, err := s.svc.CreateDeadMessage(model.DeadMessage{
		QueueID: req.QueueID,
		TaskID:  req.TaskID,
		Reason:  req.Reason,
		Payload: req.Payload,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, dm)
}

func (s *Server) listDeadMessages(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DeadMessageFilter{
		QueueID: r.URL.Query().Get("queue_id"),
		Reason:  r.URL.Query().Get("reason"),
	}
	items, total, err := s.svc.ListDeadMessages(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDeadMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	dm, err := s.svc.GetDeadMessage(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, dm)
}

func (s *Server) deleteDeadMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDeadMessage(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) replayDeadMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := s.svc.ReplayDeadMessage(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}
