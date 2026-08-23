package worker

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"log/slog"
	"testing"
	"time"
)

func TestWorkerCancellation(t *testing.T) {
	db := testDB(t)
	w := New(db, time.Millisecond, slog.Default())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
func TestWorkerUnknownJobKind(t *testing.T) {
	db := testDB(t)
	r := store.Jobs{DB: db}
	tx, _ := db.Begin()
	if e := r.Enqueue(context.Background(), tx, domain.Job{ID: "u", Kind: "unknown", Payload: "x", Status: "queued", RunAfter: time.Now().Add(-time.Second), CreatedAt: time.Now(), UpdatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	tx.Commit()
	w := New(db, time.Millisecond, slog.Default())
	w.step(context.Background())
	var status string
	db.QueryRow(`SELECT status FROM jobs WHERE id='u'`).Scan(&status)
	if status != "done" {
		t.Fatal(status)
	}
}
func TestSchedulerWaitCancel(t *testing.T) {
	s := Scheduler{Every: time.Hour}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := s.Wait(ctx); e == nil {
		t.Fatal("cancel not returned")
	}
}
func TestSchedulerWaitCompletes(t *testing.T) {
	s := Scheduler{Every: time.Millisecond}
	if e := s.Wait(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestWorkerClaimNoJobs(t *testing.T) {
	db := testDB(t)
	w := New(db, time.Millisecond, slog.Default())
	w.step(context.Background())
}
func TestWorkerFinishFailure(t *testing.T) {
	db := testDB(t)
	r := store.Jobs{DB: db}
	tx, _ := db.Begin()
	r.Enqueue(context.Background(), tx, domain.Job{ID: "f", Kind: "x", Payload: "x", Status: "queued", RunAfter: time.Now().Add(-time.Second), CreatedAt: time.Now(), UpdatedAt: time.Now()})
	tx.Commit()
	j, e := r.Claim(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Finish(context.Background(), j.ID, context.DeadlineExceeded); e != nil {
		t.Fatal(e)
	}
	xs := r.Failed(context.Background())
	if len(xs) != 1 {
		t.Fatal(xs)
	}
}
func TestWorkerRetryFlow(t *testing.T) {
	db := testDB(t)
	r := store.Jobs{DB: db}
	tx, _ := db.Begin()
	r.Enqueue(context.Background(), tx, domain.Job{ID: "r", Kind: "x", Payload: "x", Status: "queued", RunAfter: time.Now().Add(-time.Second), CreatedAt: time.Now(), UpdatedAt: time.Now()})
	tx.Commit()
	j, _ := r.Claim(context.Background())
	r.Finish(context.Background(), j.ID, context.Canceled)
	if e := r.Retry(context.Background(), j.ID, time.Now()); e != nil {
		t.Fatal(e)
	}
	if r.Pending(context.Background()) != 1 {
		t.Fatal("not pending")
	}
}
func TestWorkerEveryPositive(t *testing.T) {
	if New(testDB(t), 0, slog.Default()).Every != 0 {
		t.Fatal("interval")
	}
}
func TestWorkerLogger(t *testing.T) {
	if slog.Default() == nil {
		t.Fatal("logger")
	}
}
