package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type CartItem struct {
	ProductID int64  `json:"product_id"`
	Title     string `json:"title"`
	Price     int    `json:"price"`
	Quantity  int    `json:"quantity"`
}

func (db *DB) ListCart(_context context.Context, userID int64) ([]CartItem, error) {
	rows, err := db.pool.Query(_context, `
		select p.id, p.title, p.price, c.quantity
		from cart_items c
		join products p on p.id = c.product_id
		where c.user_id = $1
		order by p.id
	`, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []CartItem{}

	for rows.Next() {
		var it CartItem
		if err := rows.Scan(&it.ProductID, &it.Title, &it.Price, &it.Quantity); err != nil {
			return nil, err
		}

		items = append(items, it)
	}

	return items, rows.Err()
}

func (db *DB) AddCart(_context context.Context, userID, productID int64, quantity int) error {
	if quantity < 1 {
		return ErrBadInput
	}

	var stock int

	err := db.pool.QueryRow(_context, `select stock from products where id = $1`, productID).Scan(&stock)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	if err != nil {
		return err
	}

	var current int

	err = db.pool.QueryRow(_context, `
		select quantity from cart_items where user_id = $1 and product_id = $2
	`, userID, productID).Scan(&current)

	if errors.Is(err, pgx.ErrNoRows) {
		current = 0
	} else if err != nil {
		return err
	}

	if current+quantity > stock {
		return ErrNotEnough
	}

	_, err = db.pool.Exec(_context, `
		insert into cart_items (user_id, product_id, quantity)
		values ($1, $2, $3)
		on conflict (user_id, product_id)
		do update set quantity = cart_items.quantity + excluded.quantity
	`, userID, productID, quantity)

	return err
}

func (db *DB) SetCartQuantity(_context context.Context, userID, productID int64, quantity int) error {
	if quantity < 1 {
		return ErrBadInput
	}

	var stock int

	err := db.pool.QueryRow(_context, `
		select stock from products where id = $1
	`, productID).Scan(&stock)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	if err != nil {
		return err
	}

	if quantity > stock {
		return ErrNotEnough
	}

	tag, err := db.pool.Exec(_context, `
		update cart_items set quantity = $3
		where user_id = $1 and product_id = $2
	`, userID, productID, quantity)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (db *DB) DeleteCartItem(_context context.Context, userID, productID int64) error {
	_, err := db.pool.Exec(_context, `
		delete from cart_items where user_id = $1 and product_id = $2
	`, userID, productID)

	return err
}
