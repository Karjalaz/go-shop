package httpapi

import (
	"net/http"
	"os"
	"time"
)

func (s *Server) debugSet(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("DEBUG") != "1" {
		http.NotFound(w, r)
		return
	}

	var req struct {
		Key     string `json:"key"`
		Value   string `json:"value"`
		Seconds int    `json:"seconds"`
	}

	if err := readJSON(w, r, &req); err != nil || req.Key == "" {
		writeError(w, http.StatusBadRequest, "нужны key и value")
		return
	}

	ttl := 30 * time.Second

	if req.Seconds > 0 {
		ttl = time.Duration(req.Seconds) * time.Second
	}

	if err := s.sessions.DebugSet(r.Context(), req.Key, req.Value, ttl); err != nil {
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) debugGet(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("DEBUG") != "1" {
		http.NotFound(w, r)
		return
	}

	val, err := s.sessions.DebugGet(r.Context(), r.PathValue("key"))

	if err != nil {
		writeError(w, http.StatusNotFound, "нет ключа")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"value": val})
}
