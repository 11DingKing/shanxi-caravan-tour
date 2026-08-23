package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
)

func TestRoutePublishRequiresAdmin(t *testing.T) {
	db := testDB(t)
	s := Routes{Repo: store.Routes{DB: db}, Camps: store.Camps{DB: db}}
	a := domain.User{ID: "a", Role: domain.RoleAdmin}
	if _, e := s.Create(context.Background(), "r", "Taihang", "Shanxi", a); e != nil {
		t.Fatal(e)
	}
	if e := s.Publish(context.Background(), "r", domain.User{ID: "o", Role: domain.RoleOperator}); e != domain.ErrUnauthorized {
		t.Fatalf("%v", e)
	}
	if e := s.Publish(context.Background(), "r", a); e != nil {
		t.Fatal(e)
	}
}
