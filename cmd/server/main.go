package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/11DingKing/shanxi-caravan-tour/internal/config"
	"github.com/11DingKing/shanxi-caravan-tour/internal/httpapi"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"github.com/11DingKing/shanxi-caravan-tour/internal/worker"
)

func main() {
	cfg := config.Load()
	db, err := store.Open(cfg.DatabasePath)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	if err = store.Migrate(db); err != nil {
		slog.Error("migration", "err", err)
		os.Exit(1)
	}
	server := httpapi.New(db, slog.Default())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	w := worker.New(db, cfg.WorkerInterval, slog.Default())
	go w.Run(ctx)
	httpServer := &http.Server{Addr: cfg.Addr, Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http", "err", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdown)
}
