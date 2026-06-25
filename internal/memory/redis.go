package memory

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	client *redis.Client
}

func New(addr string) *Store {

	return &Store{
		client: redis.NewClient(
			&redis.Options{
				Addr: addr,
			},
		),
	}
}

func (s *Store) Save(user string, message string) error {

	return s.client.Set(
		context.Background(),
		"memory:"+user,
		message,
		time.Hour*24,
	).Err()
}

func (s *Store) Get(user string) (string, error) {

	return s.client.Get(
		context.Background(),
		"memory:"+user,
	).Result()
}