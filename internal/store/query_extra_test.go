package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func seedQuery(t *testing.T) *sql.DB {
	db := testDB(t)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u1','U1','traveler',datetime('now')),('u2','U2','traveler',datetime('now'))`)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r1','R1','Shanxi','published',datetime('now')),('r2','R2','Datong','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c1','r1','C1',10,'open',datetime('now')),('c2','r2','C2',10,'open',datetime('now'))`)
	return db
}
func TestQueryStatusFilter(t *testing.T) {
	db := seedQuery(t)
	db.Exec(`INSERT INTO bookings(id,user_id,route_id,camp_id,status,guests,idempotency_key,start_at,end_at,created_at,updated_at) VALUES('b1','u1','r1','c1','pending',1,'q1',datetime('now','+1 day'),datetime('now','+2 day'),datetime('now'),datetime('now')),('b2','u1','r1','c1','cancelled',1,'q2',datetime('now','+3 day'),datetime('now','+4 day'),datetime('now'),datetime('now'))`)
	p, e := (Bookings{DB: db}).Query(context.Background(), BookingQuery{Status: "pending"})
	if e != nil || p.Total != 1 {
		t.Fatalf("%+v %v", p, e)
	}
}
func TestQueryRouteFilter(t *testing.T) {
	db := seedQuery(t)
	db.Exec(`INSERT INTO bookings(id,user_id,route_id,camp_id,status,guests,idempotency_key,start_at,end_at,created_at,updated_at) VALUES('b1','u1','r1','c1','pending',1,'q3',datetime('now','+1 day'),datetime('now','+2 day'),datetime('now'),datetime('now')),('b2','u2','r2','c2','pending',1,'q4',datetime('now','+3 day'),datetime('now','+4 day'),datetime('now'),datetime('now'))`)
	p, e := (Bookings{DB: db}).Query(context.Background(), BookingQuery{RouteID: "r2"})
	if e != nil || p.Total != 1 || p.Rows[0]["id"] != "b2" {
		t.Fatalf("%+v %v", p, e)
	}
}
func TestQueryPaginationOffset(t *testing.T) {
	db := seedQuery(t)
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("b%d", i)
		key := fmt.Sprintf("q%d", i)
		db.Exec(`INSERT INTO bookings(id,user_id,route_id,camp_id,status,guests,idempotency_key,start_at,end_at,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, id, "u1", "r1", "c1", "pending", 1, key, "2026-08-24T00:00:00Z", "2026-08-25T00:00:00Z", "2026-08-23T00:00:00Z", "2026-08-23T00:00:00Z")
	}
	p, e := (Bookings{DB: db}).Query(context.Background(), BookingQuery{Limit: 2, Offset: 1})
	if e != nil || len(p.Rows) != 2 || p.Total != 3 {
		t.Fatalf("%+v %v", p, e)
	}
}
func TestStatusCounts(t *testing.T) {
	db := seedQuery(t)
	db.Exec(`INSERT INTO bookings(id,user_id,route_id,camp_id,status,guests,idempotency_key,start_at,end_at,created_at,updated_at) VALUES('b1','u1','r1','c1','pending',1,'q5',datetime('now'),datetime('now','+1 day'),datetime('now'),datetime('now'))`)
	m := (Bookings{DB: db}).StatusCounts(context.Background(), "u1")
	if m["pending"] != 1 {
		t.Fatal(m)
	}
}
func TestActiveCount(t *testing.T) {
	db := seedQuery(t)
	if n := (Bookings{DB: db}).ActiveCount(context.Background(), "c1"); n != 0 {
		t.Fatal(n)
	}
}
func TestAuditRecentAndCount(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO audits(entity_type,entity_id,action,outcome,request_id,detail,created_at) VALUES('booking','b','x','success','r','d',datetime('now'))`)
	r := Audits{DB: db}
	xs, e := r.Recent(context.Background(), 10)
	if e != nil || len(xs) != 1 {
		t.Fatalf("%v", e)
	}
	n, e := r.Count(context.Background(), "booking")
	if e != nil || n != 1 {
		t.Fatalf("%d %v", n, e)
	}
}
func TestAuditSince(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO audits(entity_type,entity_id,action,outcome,request_id,detail,created_at) VALUES('booking','b','x','success','r','d',datetime('now'))`)
	xs, e := (Audits{DB: db}).Since(context.Background(), time.Now().Add(-time.Hour))
	if e != nil || len(xs) != 1 {
		t.Fatalf("%d %v", len(xs), e)
	}
}
func TestFailedJobsList(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO jobs(id,kind,payload,status,attempts,run_after,created_at,updated_at) VALUES('j','mail','x','failed',2,datetime('now'),datetime('now'),datetime('now'))`)
	xs := (Jobs{DB: db}).Failed(context.Background())
	if len(xs) != 1 || xs[0].Attempts != 2 {
		t.Fatal(xs)
	}
}
func TestJobPendingCount(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO jobs(id,kind,payload,status,run_after,created_at,updated_at) VALUES('j1','mail','x','queued',datetime('now'),datetime('now'),datetime('now')),('j2','mail','x','running',datetime('now'),datetime('now'),datetime('now'))`)
	if n := (Jobs{DB: db}).Pending(context.Background()); n != 2 {
		t.Fatal(n)
	}
}
func TestJobRetryMissing(t *testing.T) {
	db := testDB(t)
	if e := (Jobs{DB: db}).Retry(context.Background(), "missing", time.Now()); e == nil {
		t.Fatal("missing retry")
	}
}
func TestEventPersistenceShape(t *testing.T) {
	e := domain.Event{ID: "e", Type: domain.EventBookingCreated, Payload: map[string]string{"booking": "b"}}
	if e.Retryable() != true {
		t.Fatal("retry")
	}
	e.MarkAttempt()
	if e.Attempts != 1 {
		t.Fatal(e)
	}
}
