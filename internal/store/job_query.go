package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

func (r Jobs) Pending(ctx context.Context) int {
	var n int
	_ = r.DB.QueryRowContext(ctx, `SELECT count(*) FROM jobs WHERE status IN ('queued','running')`).Scan(&n)
	return n
}
func (r Jobs) Failed(ctx context.Context) []domain.Job {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,kind,payload,status,attempts,run_after,last_error,created_at,updated_at FROM jobs WHERE status='failed' ORDER BY updated_at DESC`)
	if e != nil {
		return []domain.Job{}
	}
	defer rows.Close()
	out := []domain.Job{}
	for rows.Next() {
		var j domain.Job
		var run, created, updated string
		if rows.Scan(&j.ID, &j.Kind, &j.Payload, &j.Status, &j.Attempts, &run, &j.LastError, &created, &updated) == nil {
			j.RunAfter, _ = time.Parse(time.RFC3339, run)
			j.CreatedAt, _ = time.Parse(time.RFC3339, created)
			j.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
			out = append(out, j)
		}
	}
	return out
}
func (r Jobs) Retry(ctx context.Context, id string, after time.Time) error {
	res, e := r.DB.ExecContext(ctx, `UPDATE jobs SET status='queued',run_after=?,last_error='',updated_at=? WHERE id=? AND status='failed'`, after.UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339), id)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return sql.ErrNoRows
	}
	return nil
}
