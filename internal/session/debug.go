package session

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func (s *Store) DebugSet(_context context.Context, key, value string, ttl time.Duration) error {
	if key == "" || strings.Contains(key, ":") {
		return errors.New("bad key")
	}

	return s.rdb.Set(_context, "debug:"+key, value, ttl).Err()
}

func (s *Store) DebugGet(_context context.Context, key string) (string, error) {
	val, err := s.rdb.Get(_context, "debug: "+key).Result()

	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}

	return val, err
}
