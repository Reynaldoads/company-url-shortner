package settings

import (
	"time"
)

type Settings struct {
	CORS struct {
		AllowedOrigins []string `default:"*" split_words:"true"`
	}

	Router struct {
		Context string `default:"/api"`
	}

	Server struct {
		Port         uint          `default:"8080"`
		ReadTimeout  time.Duration `default:"10s"`
		WriteTimeout time.Duration `default:"10s"`
	}

	Postgres struct {
		DSN string `default:"postgres://user:password@localhost:5432/dbname?sslmode=disable"`
	}

	Redis struct {
		RedisAddr      string        `default:"redis:6379"`
		CacheThreshold uint          `default:"10"`
		CacheTTL       time.Duration `default:"24h"`
	}
}
