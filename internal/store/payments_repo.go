package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Payments struct{ DB *sql.DB }

func (r Payments) Create(ctx context.Context, tx *sql.Tx, p domain.Payment) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO payments(id,booking_id,amount_cents,status,provider_ref,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, p.ID, p.BookingID, p.AmountCents, p.Status, p.ProviderRef, p.CreatedAt.UTC().Format(time.RFC3339), p.UpdatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Payments) SetStatus(ctx context.Context, tx *sql.Tx, id string, from, to domain.PaymentStatus, ref string) error {
	res, e := tx.ExecContext(ctx, `UPDATE payments SET status=?,provider_ref=?,updated_at=? WHERE id=? AND status=?`, to, ref, time.Now().UTC().Format(time.RFC3339), id, from)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Payments) SetStatusStandalone(ctx context.Context, id string, from, to domain.PaymentStatus, ref string) error {
	res, e := r.DB.ExecContext(ctx, `UPDATE payments SET status=?,provider_ref=?,updated_at=? WHERE id=? AND status=?`, to, ref, time.Now().UTC().Format(time.RFC3339), id, from)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
