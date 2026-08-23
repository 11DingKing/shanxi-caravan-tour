package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Routes struct {
	Repo  store.Routes
	Camps store.Camps
	Audit store.Audits
}

func (s Routes) Create(ctx context.Context, id, name, region string, actor domain.User) (domain.Route, error) {
	if !domain.Allowed(actor.Role, "publish-route") {
		return domain.Route{}, domain.ErrUnauthorized
	}
	x := domain.Route{ID: id, Name: name, Region: region, Status: domain.RouteDraft, Version: 1, CreatedAt: time.Now()}
	if e := s.Repo.Create(ctx, x); e != nil {
		return x, fmt.Errorf("create route: %w", e)
	}
	return x, nil
}
func (s Routes) Publish(ctx context.Context, id string, actor domain.User) error {
	if actor.Role != domain.RoleAdmin {
		return domain.ErrUnauthorized
	}
	x, e := s.Repo.Get(ctx, id)
	if e != nil {
		return e
	}
	if !domain.CanTransitionRoute(x.Status, domain.RoutePublished) {
		return domain.ErrInvalidState
	}
	if e = s.Repo.UpdateStatus(ctx, id, x.Status, domain.RoutePublished, x.Version); e != nil {
		return e
	}
	return nil
}
func (s Routes) List(ctx context.Context, region string) ([]domain.Route, error) {
	return s.Repo.Search(ctx, region)
}
func (s Routes) CampsForRoute(ctx context.Context, id string) ([]domain.Camp, error) {
	return s.Camps.ForRoute(ctx, id)
}
