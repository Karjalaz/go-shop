package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Product struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

func (db *DB) ListProducts(ctx context.Context, q string) ([]Product, error) {
	rows, err := db.pool.Query(ctx, `
		select id, title, price, stock
		from products
		where ($1 = '' or title ilike '%' || $1 || '%')
		order by id 
	`, q)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Title, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		items = append(items, p)
	}

	return items, rows.Err()
}

func (db *DB) GetProduct(ctx context.Context, id int64) (Product, error) {
	var p Product

	err := db.pool.QueryRow(ctx, `
		select id, title, price, stock
		from products
		where id = $1
	`, id).Scan(&p.ID, &p.Title, &p.Price, &p.Stock)

	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}

	return p, err
}

func (db *DB) CreateProduct(ctx context.Context, title string, price, stock int) (Product, error) {
	var p Product

	err := db.pool.QueryRow(ctx, `
		insert into products (title, price, stock)
		values ($1, $2, $3)
		returning id, title, price, stock
	`, title, price, stock).Scan(&p.ID, &p.Title, &p.Price, &p.Stock)

	return p, err
}
