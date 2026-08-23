package store

import (
	"context"
	"database/sql"
)

type TxRunner struct{ DB *sql.DB }

func (r TxRunner) With(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
