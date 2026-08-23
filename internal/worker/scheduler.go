package worker

import (
	"context"
	"time"
)

type Scheduler struct{ Every time.Duration }

func (s Scheduler) Wait(ctx context.Context) error {
	t := time.NewTimer(s.Every)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
