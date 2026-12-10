package httpapi

import (
	"errors"
	"log"
	"net/http"
	"shop/internal/store"
)

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	order, err := s.db.CreateOrder(r.Context(), current(r.Context()).ID)

	switch {
	case errors.Is(err, store.ErrEmptyCart):
		writeError(w, http.StatusBadRequest, "корзина пуста")
		return
	case errors.Is(err, store.ErrNotEnough):
		writeError(w, http.StatusConflict, "не хватает остатка")
		return
	case err != nil:
		log.Printf("order: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := s.db.ListOrders(r.Context(), current(r.Context()).ID)

	if err != nil {
		log.Printf("orders: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}

	writeJSON(w, http.StatusOK, orders)
}
