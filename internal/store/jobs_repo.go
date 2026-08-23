package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Jobs struct{ DB *sql.DB }

func (r Jobs) Enqueue(ctx context.Context, tx *sql.Tx, j domain.Job) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO jobs(id,kind,payload,status,attempts,run_after,last_error,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`, j.ID, j.Kind, j.Payload, j.Status, j.Attempts, j.RunAfter.UTC().Format(time.RFC3339), j.LastError, j.CreatedAt.UTC().Format(time.RFC3339), j.UpdatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Jobs) EnqueueStandalone(ctx context.Context, j domain.Job) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO jobs(id,kind,payload,status,attempts,run_after,last_error,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`, j.ID, j.Kind, j.Payload, j.Status, j.Attempts, j.RunAfter.UTC().Format(time.RFC3339), j.LastError, j.CreatedAt.UTC().Format(time.RFC3339), j.UpdatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Jobs) Claim(ctx context.Context) (domain.Job, error) {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return domain.Job{}, e
	}
	defer tx.Rollback()
	var j domain.Job
	var run, created, updated string
	e = tx.QueryRowContext(ctx, `SELECT id,kind,payload,status,attempts,run_after,last_error,created_at,updated_at FROM jobs WHERE status='queued' AND julianday(run_after)<=julianday('now') ORDER BY run_after LIMIT 1`).Scan(&j.ID, &j.Kind, &j.Payload, &j.Status, &j.Attempts, &run, &j.LastError, &created, &updated)
	if e == sql.ErrNoRows {
		return j, domain.ErrNotFound
	}
	if e != nil {
		return j, e
	}
	res, e := tx.ExecContext(ctx, `UPDATE jobs SET status='running',attempts=attempts+1,updated_at=? WHERE id=? AND status='queued'`, time.Now().UTC().Format(time.RFC3339), j.ID)
	if e != nil {
		return j, e
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return j, domain.ErrConflict
	}
	if e = tx.Commit(); e != nil {
		return j, e
	}
	j.Status = "running"
	j.Attempts++
	j.RunAfter, _ = time.Parse(time.RFC3339, run)
	return j, nil
}
func (r Jobs) Finish(ctx context.Context, id string, err error) error {
	status := "done"
	last := ""
	if err != nil {
		status = "failed"
		last = err.Error()
	}
	_, e := r.DB.ExecContext(ctx, `UPDATE jobs SET status=?,last_error=?,updated_at=? WHERE id=?`, status, last, time.Now().UTC().Format(time.RFC3339), id)
	return e
}
