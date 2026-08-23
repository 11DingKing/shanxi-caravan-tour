package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
)

func TestAuthRegistration(t *testing.T) {
	db := testDB(t)
	a := Auth{Users: store.Users{DB: db}}
	u, e := a.Register(context.Background(), "u", "traveler", domain.RoleTraveler)
	if e != nil || u.ID != "u" {
		t.Fatalf("%+v %v", u, e)
	}
	if e = a.Authorize(context.Background(), "u", "publish-route"); e != domain.ErrUnauthorized {
		t.Fatalf("auth %v", e)
	}
	_ = sql.ErrNoRows
}
