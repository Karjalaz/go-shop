package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// db == single connection pool with postgres
type DB struct {
	pool *pgxpool.Pool
}

func Open(url string) (*DB, error) {
	var last error
	for try := 1; try <= 20; try++ {
		pool, err := pgxpool.New(context.Background(), url)

		if err == nil {
			_context, cancel := context.WithTimeout(context.Background(), 2*time.Second) //
			err = pool.Ping(_context)
			cancel()

			if err == nil {
				return &DB{pool: pool}, nil
			}
			pool.Close()
		}
		last = err
		time.Sleep(time.Second)
	}

	return nil, fmt.Errorf("postgres: %w", last)
}

func (db *DB) Close() {
	db.pool.Close()
}
