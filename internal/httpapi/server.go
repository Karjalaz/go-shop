package httpapi

import (
	"context"
	"net/http"
	"strconv"

	"shop/internal/session"
	"shop/internal/store"
)

type ctxKey int

const userKey ctxKey = 1

type currentUser struct {
	ID    int64
	Email string
}

type Server struct {
	db       *store.DB
	sessions *session.Store
	origin   string
}

func New(db *store.DB, sessions *session.Store, origin string) *Server {
	return &Server{db: db, sessions: sessions, origin: origin}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// health
	mux.HandleFunc("GET /health", s.health)

	// products
	mux.HandleFunc("GET /products", s.listProducts)
	mux.HandleFunc("GET /products/{id}", s.getProduct)
	mux.HandleFunc("POST /products", s.createProduct)

	// auth
	mux.HandleFunc("POST /register", s.register)
	mux.HandleFunc("POST /login", s.login)
	mux.HandleFunc("POST /logout", s.logout)
	mux.HandleFunc("GET /me", s.auth(s.me))

	// cart
	mux.HandleFunc("GET /cart", s.auth(s.getCart))
	mux.HandleFunc("POST /cart", s.auth(s.addCart))
	mux.HandleFunc("PATCH /cart/{productID}", s.auth(s.patchCart))
	mux.HandleFunc("DELETE /cart/{productID}", s.auth(s.deleteCart))

	// orders
	mux.HandleFunc("POST /orders", s.auth(s.createOrder))
	mux.HandleFunc("GET /orders", s.auth(s.listOrders))

	return logRequests(s.cors(mux))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// auth wraps handler: firstly the session and then the handler
func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.userFromCookie(r)

		if err != nil {
			writeError(w, http.StatusUnauthorized, "нужен вход")
			return
		}

		_context := context.WithValue(r.Context(), userKey, user)
		next(w, r.WithContext(_context))
	}
}

func (s *Server) userFromCookie(r *http.Request) (currentUser, error) {
	c, err := r.Cookie("session")

	if err != nil || c.Value == "" {
		return currentUser{}, session.ErrNotFound
	}

	u, err := s.sessions.Get(r.Context(), c.Value)

	if err != nil {
		return currentUser{}, err
	}

	return currentUser{ID: u.ID, Email: u.Email}, nil
}

func current(_context context.Context) currentUser {
	u, _ := _context.Value(userKey).(currentUser)

	return u
}

func pathInt(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}
