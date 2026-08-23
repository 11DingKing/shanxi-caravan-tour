package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Notifications struct {
	DB   *store.TxRunner
	Jobs store.Jobs
}

func (s Notifications) Queue(ctx context.Context, kind, payload string) error {
	now := time.Now()
	return s.DB.With(ctx, func(tx *sql.Tx) error {
		return s.Jobs.Enqueue(ctx, tx, domain.Job{ID: fmt.Sprintf("job-%d", now.UnixNano()), Kind: kind, Payload: payload, Status: "queued", RunAfter: now, CreatedAt: now, UpdatedAt: now})
	})
}
