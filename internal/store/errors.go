package store

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrNotEnough = errors.New("not enough stock")
	ErrEmptyCart = errors.New("empty cart")
	ErrBadInput  = errors.New("bad input")
)

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	// 23505 = postgress code for 'not unique'
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
