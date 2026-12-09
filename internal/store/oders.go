package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type OrderItem struct {
	ProductID int64  `json:"product_id"`
	Title     string `json:"title"`
	Price     int    `json:"price"`
	Quantity  int    `json:"quantity"`
}

type Order struct {
	ID        int64       `json:"id"`
	Total     int         `json:"total"`
	CreatedAt time.Time   `json:"created_at"`
	Items     []OrderItem `json:"items"`
}

func (db *DB) CreateOrder(_context context.Context, userID int64) (Order, error) {
	tx, err := db.pool.Begin(_context)

	if err != nil {
		return Order{}, err
	}

	defer tx.Rollback(_context)

	rows, err := tx.Query(_context, `
		select p.id, p.title, p.price, c.quantity
		from cart_items c
		join products p on p.id = c.product_id
		where c.user_id = $1
		order by p.id
	`, userID)

	if err != nil {
		return Order{}, err
	}

	lines := []OrderItem{}

	for rows.Next() {
		var it OrderItem
		if err := rows.Scan(&it.ProductID, &it.Title, &it.Price, &it.Quantity); err != nil {
			rows.Close()
			return Order{}, err
		}

		lines = append(lines, it)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return Order{}, err
	}

	rows.Close()
	if len(lines) == 0 {
		return Order{}, ErrEmptyCart
	}

	total := 0

	for i, it := range lines {
		var title string
		var price int

		err := tx.QueryRow(_context, `
			update products
			set stock = stock - $2
			where id = $1 and stock >= $2
			returning title, price
		`, it.ProductID, it.Quantity).Scan(&title, &price)

		if errors.Is(err, pgx.ErrNoRows) {
			return Order{}, ErrNotEnough
		}

		if err != nil {
			return Order{}, err
		}

		lines[i].Title = title
		lines[i].Price = price
		total += price * it.Quantity
	}

	var order Order

	err = tx.QueryRow(_context, `
		insert into orders (user_id, total)
		values ($1, $2)
		returning id, total, created_at
	`, userID, total).Scan(&order.ID, &order.Total, &order.CreatedAt)

	if err != nil {
		return Order{}, err
	}

	for _, it := range lines {
		_, err := tx.Exec(_context, `
			insert into order_items (order_id, product_id, title, price, quantity)
			values ($1, $2, $3, $4, $5)
		`, order.ID, it.ProductID, it.Title, it.Price, it.Quantity)

		if err != nil {
			return Order{}, err
		}
	}

	if _, err := tx.Exec(_context, `delete from cart_items where user_id = $1`, userID); err != nil {
		return Order{}, err
	}

	if err := tx.Commit(_context); err != nil {
		return Order{}, err
	}

	order.Items = lines

	return order, nil
}

func (db *DB) ListOrders(_context context.Context, userID int64) ([]Order, error) {
	rows, err := db.pool.Query(_context, `
		select id, total, created_at
		from orders
		where user_id = $1
		order by created_at desc, id desc
	`, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	orders := []Order{}

	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.Total, &o.CreatedAt); err != nil {
			return nil, err
		}

		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows.Close()

	for i := range orders {
		items, err := db.listOrderItems(_context, orders[i].ID)
		if err != nil {
			return nil, err
		}

		orders[i].Items = items
	}

	return orders, nil
}

func (db *DB) listOrderItems(_context context.Context, orderID int64) ([]OrderItem, error) {
	rows, err := db.pool.Query(_context, `
		select product_id, title, price, quantity
		from order_items
		where order_id = $1
		order by id
	`, orderID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []OrderItem{}

	for rows.Next() {
		var it OrderItem

		if err := rows.Scan(&it.ProductID, &it.Title, &it.Price, &it.Quantity); err != nil {
			return nil, err
		}

		items = append(items, it)
	}

	return items, rows.Err()
}
