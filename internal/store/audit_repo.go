package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Audits struct{ DB *sql.DB }

func (r Audits) Record(ctx context.Context, tx *sql.Tx, a domain.Audit) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO audits(actor_id,entity_type,entity_id,action,outcome,request_id,detail,created_at) VALUES(?,?,?,?,?,?,?,?)`, a.ActorID, a.EntityType, a.EntityID, a.Action, a.Outcome, a.RequestID, a.Detail, a.CreatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Audits) RecordStandalone(ctx context.Context, a domain.Audit) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO audits(actor_id,entity_type,entity_id,action,outcome,request_id,detail,created_at) VALUES(?,?,?,?,?,?,?,?)`, a.ActorID, a.EntityType, a.EntityID, a.Action, a.Outcome, a.RequestID, a.Detail, a.CreatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Audits) List(ctx context.Context, entity, id string) ([]domain.Audit, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,COALESCE(actor_id,''),entity_type,entity_id,action,outcome,request_id,detail,created_at FROM audits WHERE entity_type=? AND entity_id=? ORDER BY id`, entity, id)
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
