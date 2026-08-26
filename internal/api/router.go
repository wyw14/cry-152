package api

import (
	"github.com/go-chi/chi/v5"
	"net/http"
)

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", s.health)
	r.Get("/api/operations", s.operations)
	r.Get("/api/equipment", s.equipment)
	r.Get("/api/interlocks", s.interlocks)
	r.Get("/api/incidents", s.incidents)
	r.Get("/api/status", s.status)
	r.Handle("/*", http.FileServer(http.Dir("web")))
	return s.WithHeaders(r)
}
