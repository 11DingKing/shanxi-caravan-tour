package config

import (
	"os"
	"time"
)

type Config struct {
	Addr, DatabasePath string
	WorkerInterval     time.Duration
}

func Load() Config {
	interval := 5 * time.Second
	if raw := os.Getenv("WORKER_INTERVAL"); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			interval = d
		}
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	path := os.Getenv("DATABASE_PATH")
	if path == "" {
		path = "./data/caravan.db"
	}
	return Config{Addr: addr, DatabasePath: path, WorkerInterval: interval}
}
