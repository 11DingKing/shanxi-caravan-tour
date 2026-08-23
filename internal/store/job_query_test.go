package store

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestJobRetry(t *testing.T) {
	db := testDB(t)
	r := Jobs{DB: db}
	tx, _ := db.Begin()
	if e := r.Enqueue(context.Background(), tx, domain.Job{ID: "j", Kind: "mail", Payload: "x", Status: "failed", RunAfter: time.Now(), CreatedAt: time.Now(), UpdatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	tx.Commit()
	if e := r.Retry(context.Background(), "j", time.Now()); e != nil {
		t.Fatal(e)
	}
	if r.Pending(context.Background()) != 1 {
		t.Fatal("not pending")
	}
}
