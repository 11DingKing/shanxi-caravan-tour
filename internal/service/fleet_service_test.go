package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
)

func TestFleetAvailable(t *testing.T) {
	db := testDB(t)
	s := Fleet{Repo: store.Vehicles{DB: db}, DB: &store.TxRunner{DB: db}}
	if _, e := s.Register(context.Background(), "v", "晋A0002", "RV"); e != nil {
		t.Fatal(e)
	}
	xs, e := s.Available(context.Background())
	if e != nil || len(xs) != 1 {
		t.Fatalf("%d %v", len(xs), e)
	}
	if _, e = s.Reserve(context.Background(), "v"); e != nil {
		t.Fatal(e)
	}
	xs, _ = s.Available(context.Background())
	if len(xs) != 0 {
		t.Fatal("reserved vehicle listed")
	}
}
