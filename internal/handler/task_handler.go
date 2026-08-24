package handler

import (
	"net/http"
	"strconv"
	"time"

	"taskqueue/internal/model"
	"taskqueue/pkg/httpx"
)

func (s *Server) registerTaskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tasks", s.createTask)
	mux.HandleFunc("GET /api/tasks", s.listTasks)
	mux.HandleFunc("GET /api/tasks/{id}", s.getTask)
	mux.HandleFunc("PUT /api/tasks/{id}", s.updateTask)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.deleteTask)
	mux.HandleFunc("POST /api/tasks/claim", s.claimTask)
	mux.HandleFunc("POST /api/tasks/{id}/success", s.markTaskSuccess)
	mux.HandleFunc("POST /api/tasks/{id}/fail", s.markTaskFailed)
	mux.HandleFunc("POST /api/tasks/{id}/retry", s.retryTask)
}

type createTaskRequest struct {
	QueueID     string     `json:"queue_id"`
	Payload     string     `json:"payload"`
	Priority    int        `json:"priority"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateTask(model.Task{QueueID: req.QueueID, Payload: req.Payload, Priority: req.Priority, ScheduledAt: req.ScheduledAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	priority, _ := strconv.Atoi(r.URL.Query().Get("priority"))
	filter := model.TaskFilter{
		QueueID:  r.URL.Query().Get("queue_id"),
		Status:   r.URL.Query().Get("status"),
		Priority: priority,
	}
	items, total, err := s.svc.ListTasks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := s.svc.GetTask(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type updateTaskRequest struct {
	Payload     string     `json:"payload"`
	Priority    int        `json:"priority"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

func (s *Server) updateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.UpdateTask(id, model.Task{Payload: req.Payload, Priority: req.Priority, ScheduledAt: req.ScheduledAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteTask(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type claimTaskRequest struct {
	QueueID string `json:"queue_id"`
}

func (s *Server) claimTask(w http.ResponseWriter, r *http.Request) {
	var req claimTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if req.QueueID == "" {
		httpx.BadRequest(w, "queue_id 不能为空")
		return
	}
	t, err := s.svc.ClaimTask(req.QueueID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) markTaskSuccess(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := s.svc.MarkTaskSuccess(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type markTaskFailedRequest struct {
	LastError string `json:"last_error"`
}

func (s *Server) markTaskFailed(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req markTaskFailedRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.MarkTaskFailed(id, req.LastError)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) retryTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := s.svc.RetryTask(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}
