package store

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestUsersCRUD(t *testing.T) {
	db := testDB(t)
	r := Users{DB: db}
	u := domain.User{ID: "u1", Name: "Li", Role: domain.RoleTraveler, CreatedAt: time.Now()}
	if e := r.Create(context.Background(), u); e != nil {
		t.Fatal(e)
	}
	got, e := r.Get(context.Background(), "u1")
	if e != nil || got.Name != "Li" {
		t.Fatalf("%+v %v", got, e)
	}
	list, e := r.List(context.Background(), domain.RoleTraveler)
	if e != nil || len(list) != 1 {
		t.Fatalf("%d %v", len(list), e)
	}
}
