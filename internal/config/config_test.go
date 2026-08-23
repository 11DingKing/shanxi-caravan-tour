package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	os.Unsetenv("ADDR")
	os.Unsetenv("DATABASE_PATH")
	c := Load()
	if c.Addr == "" || c.DatabasePath == "" || c.WorkerInterval <= 0 {
		t.Fatal("invalid defaults")
	}
}
func TestConfiguredInterval(t *testing.T) {
	t.Setenv("WORKER_INTERVAL", "250ms")
	c := Load()
	if c.WorkerInterval != 250*time.Millisecond {
		t.Fatalf("got %v", c.WorkerInterval)
	}
}
