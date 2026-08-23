package store

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestRouteLifecycle(t *testing.T) {
	db := testDB(t)
	r := Routes{DB: db}
	x := domain.Route{ID: "r1", Name: "Taihang", Region: "Shanxi", Status: domain.RouteDraft, Version: 1, CreatedAt: time.Now()}
	if e := r.Create(context.Background(), x); e != nil {
		t.Fatal(e)
	}
	if e := r.UpdateStatus(context.Background(), "r1", domain.RouteDraft, domain.RoutePublished, 1); e != nil {
		t.Fatal(e)
	}
	got, e := r.Get(context.Background(), "r1")
	if e != nil || got.Status != domain.RoutePublished {
		t.Fatalf("%+v %v", got, e)
	}
	if e := r.UpdateStatus(context.Background(), "r1", domain.RouteDraft, domain.RouteArchived, 1); e != domain.ErrConflict {
		t.Fatalf("expected conflict, got %v", e)
	}
}
