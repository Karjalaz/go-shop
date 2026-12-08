package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func (db *DB) CreateUser(_context context.Context, email, password string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return User{}, err
	}

	var u User
	err = db.pool.QueryRow(_context, `
		insert into users (email, password_hash)
		values ($1, $2)
		returning id, email
	`, email, string(hash)).Scan(&u.ID, &u.Email)

	if isUnique(err) {
		return User{}, ErrConflict
	}

	return u, err
}

// CheckPassword returns ErrNotFound if user is not existing and if password is incorrect
// From the outside this looks identical
func (db *DB) CheckPassword(_context context.Context, email, password string) (User, error) {
	var u User
	var hash string

	err := db.pool.QueryRow(_context, `
		select id, email, password_hash
		from users
		where email = $1
	`, email).Scan(&u.ID, &u.Email, &hash)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}

	if err != nil {
		return User{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return User{}, ErrNotFound
	}

	return u, nil
}
