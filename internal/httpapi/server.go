package httpapi

import (
	"net/http"
	"strconv"

	"shop/internal/session"
	"shop/internal/store"
)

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

	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /products", s.listProducts)
	mux.HandleFunc("GET /products/{id}", s.getProduct)
	mux.HandleFunc("POST /products", s.createProduct)

	mux.HandleFunc("POST /debug/kv", s.debugSet)
	mux.HandleFunc("GET /debug/kv/{key}", s.debugGet)

	mux.HandleFunc("POST /register", s.register)

	return logRequests(mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func pathInt(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}
