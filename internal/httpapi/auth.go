package httpapi

import (
	"errors"
	"log"
	"net/http"
	"shop/internal/store"
	"strings"
)

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать json")
		return
	}

	email := normalizeEmail(req.Email)
	if !validEmail(email) {
		writeError(w, http.StatusBadRequest, "нужен корректный email")
		return
	}

	if n := len(req.Password); n < 8 || n > 72 {
		writeError(w, http.StatusBadRequest, "пароль от 8 до 72 байт")
		return
	}

	user, err := s.db.CreateUser(r.Context(), email, req.Password)

	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "такой email уже зарегистрирован")
		return
	}

	if err != nil {
		log.Printf("register: %v", err)
		writeError(w, http.StatusInternalServerError, "внутрення ошибка")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// is there any other way to validate email?
func validEmail(s string) bool {
	return strings.Contains(s, "@") && !strings.ContainsAny(s, " \t") && len(s) >= 3 && len(s) <= 200
}
