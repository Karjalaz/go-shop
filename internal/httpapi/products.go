package httpapi

import (
	"errors"
	"log"
	"net/http"
	"shop/internal/store"
	"strings"
)

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	items, err := s.db.ListProducts(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")))

	if err != nil {
		log.Printf("products: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt(r, "id")

	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}

	p, err := s.db.GetProduct(r.Context(), id)

	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "товар не найден")
		return
	}

	if err != nil {
		log.Printf("product: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		Price int    `json:"price"`
		Stock int    `json:"stock"`
	}

	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать json")
		return
	}

	title := strings.TrimSpace(req.Title)

	if title == "" || len(title) > 200 || req.Price <= 0 || req.Stock < 0 {
		writeError(w, http.StatusBadRequest, "проверьте название, цену или остаток")
		return
	}

	p, err := s.db.CreateProduct(r.Context(), title, req.Price, req.Stock)

	if err != nil {
		log.Printf("create product: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusCreated, p)
}
