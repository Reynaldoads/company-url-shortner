package cache

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/client"
	"time"

	"github.com/go-redis/redis/v8"
)

type Cache struct {
	redis *redis.Client
}

func NewCache(redisAddr string) *Cache {
	return &Cache{
		redis: client.NewRedisClient(redisAddr),
	}
}

func (c *Cache) GetRedirectURL(shortKey string) (string, error) {
	return c.redis.Get(client.Ctx, "shorturl:"+shortKey).Result()
}

func (c *Cache) SetRedirectURL(shortKey, longURL string, duration time.Duration) error {
	return c.redis.Set(client.Ctx, "shorturl:"+shortKey, longURL, duration).Err()
}
