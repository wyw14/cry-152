package api

import (
	"encoding/json"
	"net/http"
)

type showRequest struct {
	Name string `json:"name"`
}

func (s *Server) HandleShow(w http.ResponseWriter, r *http.Request) {
	var request showRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"show": request.Name})
}
