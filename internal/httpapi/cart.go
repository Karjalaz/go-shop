package httpapi

import (
	"errors"
	"log"
	"net/http"

	"shop/internal/store"
)

func (s *Server) getCart(w http.ResponseWriter, r *http.Request) {
	items, err := s.db.ListCart(r.Context(), current(r.Context()).ID)

	if err != nil {
		log.Printf("cart: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (s *Server) addCart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProductID int64 `json:"product_id"`
		Quantity  int   `json:"quantity"`
	}

	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать json")
		return
	}

	err := s.db.AddCart(r.Context(), current(r.Context()).ID, req.ProductID, req.Quantity)

	if s.writeCartError(w, err) {
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) patchCart(w http.ResponseWriter, r *http.Request) {
	productID, err := pathInt(r, "productID")

	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}

	var req struct {
		Quantity int `json:"quantity"`
	}

	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать json")
		return
	}

	err = s.db.SetCartQuantity(r.Context(), current(r.Context()).ID, productID, req.Quantity)

	if s.writeCartError(w, err) {
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) deleteCart(w http.ResponseWriter, r *http.Request) {
	productID, err := pathInt(r, "productID")

	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}

	if err := s.db.DeleteCartItem(r.Context(), current(r.Context()).ID, productID); err != nil {
		log.Printf("cart delete: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) writeCartError(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, store.ErrBadInput):
		writeError(w, http.StatusBadRequest, "количество должно быть больше нуля")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "товар не найден")
	case errors.Is(err, store.ErrNotEnough):
		writeError(w, http.StatusConflict, "не хватает остатка")
	default:
		log.Printf("cart: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
	}

	return true
}
