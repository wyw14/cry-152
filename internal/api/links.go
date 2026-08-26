package api

import (
	"net/http"
	"strings"
)

type Link struct {
	Label  string `json:"label"`
	Href   string `json:"href"`
	Active bool   `json:"active"`
}

func (s *Server) Navigation(path string) []Link {
	names := []string{"operations", "equipment", "interlocks", "incidents"}
	links := make([]Link, 0, len(names))
	for _, name := range names {
		links = append(links, Link{Label: strings.ToUpper(name[:1]) + name[1:], Href: "/" + name + ".html", Active: strings.Contains(path, name)})
	}
	return links
}
func (s *Server) LinkPayload(path string) map[string]any {
	return map[string]any{"links": s.Navigation(path), "status": s.StatusText(), "api": ApiCapability(), "labels": ApiLabels(), "score": ApiScore()}
}
func (s *Server) WithHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-StageRig", "control-plane")
		next.ServeHTTP(w, r)
	})
}
func (s *Server) RouteCount() int { return len(s.ProbePaths()) }
func (s *Server) EndpointNames() []string {
	return []string{"healthz", "operations", "equipment", "interlocks", "incidents", "status"}
}
func (s *Server) HasEndpoint(name string) bool {
	for _, candidate := range s.EndpointNames() {
		if candidate == name {
			return true
		}
	}
	return false
}
func (s *Server) JSONContentType() string { return "application/json" }
func (s *Server) PageContentType() string { return "text/html; charset=utf-8" }
