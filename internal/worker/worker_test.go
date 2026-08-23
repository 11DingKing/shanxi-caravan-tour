package worker

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"log/slog"
	"testing"
	"time"
)

func TestWorkerClaimsAndFinishes(t *testing.T) {
	db := testDB(t)
	tx, _ := db.Begin()
	j := domain.Job{ID: "j", Kind: "notify", Payload: "x", Status: "queued", RunAfter: time.Now().Add(-time.Second), CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if e := (store.Jobs{DB: db}).Enqueue(context.Background(), tx, j); e != nil {
		t.Fatal(e)
	}
	tx.Commit()
	w := New(db, time.Millisecond, slog.Default())
	w.step(context.Background())
	var status string
	if e := db.QueryRow(`SELECT status FROM jobs WHERE id='j'`).Scan(&status); e != nil || status != "done" {
		t.Fatalf("%s %v", status, e)
	}
}
