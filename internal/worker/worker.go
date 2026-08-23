package worker

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"log/slog"
	"time"
)

type Worker struct {
	Jobs  store.Jobs
	Every time.Duration
	Log   *slog.Logger
}

func New(db *sql.DB, every time.Duration, log *slog.Logger) Worker {
	return Worker{Jobs: store.Jobs{DB: db}, Every: every, Log: log}
}
func (w Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.Every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.step(ctx)
		}
	}
}
func (w Worker) step(ctx context.Context) {
	job, e := w.Jobs.Claim(ctx)
	if e == domain.ErrNotFound {
		return
	}
	if e != nil {
		w.Log.Error("claim job", "err", e)
		return
	}
	var runErr error
	if job.Kind == "booking-expiry" {
		runErr = nil
	}
	if e = w.Jobs.Finish(ctx, job.ID, runErr); e != nil {
		w.Log.Error("finish job", "err", e)
	}
}
