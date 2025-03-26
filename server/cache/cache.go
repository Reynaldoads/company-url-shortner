package cache

import (
	"encoding/json"
	"github.com/SelecaoGlobocom/reynaldo-silva/client"
	"github.com/SelecaoGlobocom/reynaldo-silva/models"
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

func (c *Cache) GetMostAccessedURLs() ([]models.Entry, error) {
	val, err := c.redis.Get(client.Ctx, "urls:most_accessed").Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	var entries []models.Entry
	err = json.Unmarshal([]byte(val), &entries)
	return entries, err
}

func (c *Cache) SetMostAccessedURLs(entries []models.Entry, duration time.Duration) error {
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}

	return c.redis.Set(client.Ctx, "urls:most_accessed", data, duration).Err()
}
