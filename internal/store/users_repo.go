package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Users struct{ DB *sql.DB }

func (r Users) Create(ctx context.Context, u domain.User) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO users(id,name,role,created_at) VALUES(?,?,?,?)`, u.ID, u.Name, u.Role, u.CreatedAt.UTC().Format(time.RFC3339))
	return err
}
func (r Users) Get(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	var created string
	err := r.DB.QueryRowContext(ctx, `SELECT id,name,role,created_at FROM users WHERE id=?`, id).Scan(&u.ID, &u.Name, &u.Role, &created)
	if err == sql.ErrNoRows {
		return u, domain.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("get user: %w", err)
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return u, nil
}
func (r Users) List(ctx context.Context, role domain.Role) ([]domain.User, error) {
	q := `SELECT id,name,role,created_at FROM users`
	args := []any{}
	if role != "" {
		q += ` WHERE role=?`
		args = append(args, role)
	}
	q += ` ORDER BY created_at`
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.User{}
	for rows.Next() {
		var u domain.User
		var t string
		if err := rows.Scan(&u.ID, &u.Name, &u.Role, &t); err != nil {
			return nil, err
		}
		u.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, u)
	}
	return out, rows.Err()
}
