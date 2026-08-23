package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Auth struct{ Users store.Users }

func (a Auth) Register(ctx context.Context, id, name string, role domain.Role) (domain.User, error) {
	if name == "" || id == "" {
		return domain.User{}, domain.ErrInvalidState
	}
	if role == "" {
		role = domain.RoleTraveler
	}
	u := domain.User{ID: id, Name: name, Role: role, CreatedAt: time.Now()}
	if e := a.Users.Create(ctx, u); e != nil {
		return u, fmt.Errorf("register: %w", e)
	}
	return u, nil
}
func (a Auth) Authorize(ctx context.Context, id, action string) error {
	u, e := a.Users.Get(ctx, id)
	if e != nil {
		return e
	}
	if !domain.Allowed(u.Role, action) {
		return domain.ErrUnauthorized
	}
	return nil
}
