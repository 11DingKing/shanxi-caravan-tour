package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

func (r Audits) Recent(ctx context.Context, limit int) ([]domain.Audit, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, e := r.DB.QueryContext(ctx, `SELECT id,COALESCE(actor_id,''),entity_type,entity_id,action,outcome,request_id,detail,created_at FROM audits ORDER BY id DESC LIMIT ?`, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Audit{}
	for rows.Next() {
		var a domain.Audit
		var t string
		if e = rows.Scan(&a.ID, &a.ActorID, &a.EntityType, &a.EntityID, &a.Action, &a.Outcome, &a.RequestID, &a.Detail, &t); e != nil {
			return nil, e
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, a)
	}
	return out, rows.Err()
}
func (r Audits) Count(ctx context.Context, entity string) (int, error) {
	var n int
	e := r.DB.QueryRowContext(ctx, `SELECT count(*) FROM audits WHERE entity_type=?`, entity).Scan(&n)
	if e == sql.ErrNoRows {
		return 0, nil
	}
	return n, e
}
func (r Audits) Since(ctx context.Context, at time.Time) ([]domain.Audit, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,COALESCE(actor_id,''),entity_type,entity_id,action,outcome,request_id,detail,created_at FROM audits WHERE datetime(created_at)>=datetime(?) ORDER BY id`, at.UTC().Format(time.RFC3339))
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Audit{}
	for rows.Next() {
		var a domain.Audit
		var t string
		if e = rows.Scan(&a.ID, &a.ActorID, &a.EntityType, &a.EntityID, &a.Action, &a.Outcome, &a.RequestID, &a.Detail, &t); e != nil {
			return nil, e
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, a)
	}
	return out, rows.Err()
}
