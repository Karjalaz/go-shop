package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNotFound = errors.New("session not found")

type User struct {
	ID    int64
	Email string
}

type Store struct {
	rdb *redis.Client
	ttl time.Duration
}

type record struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
}

func Open(addr string) (*Store, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr})

	var last error

	for try := 1; try <= 20; try++ {
		_context, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		last = rdb.Ping(_context).Err()

		cancel()

		if last == nil {
			return &Store{rdb: rdb, ttl: 7 * 24 * time.Hour}, nil
		}

		time.Sleep(time.Second)
	}
	_ = rdb.Close()

	return nil, fmt.Errorf("redis: %w", last)
}

func (s *Store) Close() error {
	return s.rdb.Close()
}

func (s *Store) Create(_context context.Context, userID int64, email string) (string, error) {
	buf := make([]byte, 32)

	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	id := hex.EncodeToString(buf)

	body, err := json.Marshal(record{UserID: userID, Email: email})

	if err != nil {
		return "", err
	}

	if err := s.rdb.Set(_context, "session: "+id, body, s.ttl).Err(); err != nil {
		return "", err
	}

	return id, nil
}

func (s *Store) Get(_context context.Context, id string) (User, error) {
	body, err := s.rdb.Get(_context, "session: "+id).Bytes()

	if errors.Is(err, redis.Nil) {
		return User{}, ErrNotFound
	}

	if err != nil {
		return User{}, err
	}

	var rec record

	if err := json.Unmarshal(body, &rec); err != nil {
		return User{}, err
	}

	return User{ID: rec.UserID, Email: rec.Email}, nil
}

func (s *Store) Delete(_context context.Context, id string) error {
	return s.rdb.Del(_context, "session: "+id).Err()
}
