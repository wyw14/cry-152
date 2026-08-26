package api

import (
	"encoding/json"
	"github.com/wyw14/cry-152/internal/service"
	"net/http"
)

type Server struct{ runtime *service.Runtime }

func NewServer(runtime *service.Runtime) *Server { return &Server{runtime: runtime} }
func (s *Server) Runtime() *service.Runtime      { return s.runtime }
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
