package handler

import (
	"net/http"

	"taskqueue/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.getStatsOverview)
	mux.HandleFunc("GET /api/stats/tasks-by-priority", s.getTasksByPriority)
}

func (s *Server) getStatsOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := s.svc.GetStatsOverview()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, overview)
}

func (s *Server) getTasksByPriority(w http.ResponseWriter, r *http.Request) {
	result, err := s.svc.GetTasksByPriority()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, result)
}
