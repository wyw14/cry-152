package api

import "net/http"

func (s *Server) ProbePaths() []string {
	return []string{"/healthz", "/api/operations", "/api/equipment", "/api/interlocks", "/api/incidents"}
}
func (s *Server) StatusText() string { return string(s.runtime.Status().Session.State) }
func (s *Server) NotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
}
