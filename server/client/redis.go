package client

import (
	"context"
	"github.com/go-redis/redis/v8"
)

func NewRedisClient(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: addr,
	})
}

var Ctx = context.Background()
