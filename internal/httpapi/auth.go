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

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать json")
		return
	}

	user, err := s.db.CheckPassword(r.Context(), normalizeEmail(req.Email), req.Password)

	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "неверный email или пароль")
		return
	}

	if err != nil {
		log.Printf("login: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	sid, err := s.sessions.Create(r.Context(), user.ID, user.Email)

	if err != nil {
		log.Printf("session: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	// cookie is set before body writing, headers go before JSON
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	})

	writeJSON(w, http.StatusOK, user)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil && c.Value != "" {
		if err := s.sessions.Delete(r.Context(), c.Value); err != nil {
			log.Printf("logout: %v", err)
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u := current(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"id": u.ID, "email": u.Email})

}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// is there any other way to validate email?
func validEmail(s string) bool {
	return strings.Contains(s, "@") && !strings.ContainsAny(s, " \t") && len(s) >= 3 && len(s) <= 200
}
