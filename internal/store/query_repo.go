package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type BookingQuery struct {
	UserID, RouteID, Status string
	From, To                time.Time
	Limit, Offset           int
}
type BookingPage struct {
	Rows          []map[string]any
	Total         int
	Limit, Offset int
}

func (r Bookings) Query(ctx context.Context, q BookingQuery) (BookingPage, error) {
	where := []string{"1=1"}
	args := []any{}
	if q.UserID != "" {
		where = append(where, "user_id=?")
		args = append(args, q.UserID)
	}
	if q.RouteID != "" {
		where = append(where, "route_id=?")
		args = append(args, q.RouteID)
	}
	if q.Status != "" {
		where = append(where, "status=?")
		args = append(args, q.Status)
	}
	if !q.From.IsZero() {
		where = append(where, "start_at>=?")
		args = append(args, q.From.UTC().Format(time.RFC3339))
	}
	if !q.To.IsZero() {
		where = append(where, "end_at<=?")
		args = append(args, q.To.UTC().Format(time.RFC3339))
	}
	base := strings.Join(where, " AND ")
	var total int
	if e := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM bookings WHERE "+base, args...).Scan(&total); e != nil {
		return BookingPage{}, e
	}
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)
	rows, e := r.DB.QueryContext(ctx, "SELECT id,user_id,route_id,camp_id,status,guests,start_at,end_at FROM bookings WHERE "+base+" ORDER BY start_at DESC LIMIT ? OFFSET ?", args...)
	if e != nil {
		return BookingPage{}, fmt.Errorf("query bookings: %w", e)
	}
	defer rows.Close()
	out := BookingPage{Rows: []map[string]any{}, Total: total, Limit: limit, Offset: offset}
	for rows.Next() {
		var id, user, route, camp, status, start, end string
		var guests int
		if e = rows.Scan(&id, &user, &route, &camp, &status, &guests, &start, &end); e != nil {
			return out, e
		}
		out.Rows = append(out.Rows, map[string]any{"id": id, "user_id": user, "route_id": route, "camp_id": camp, "status": status, "guests": guests, "start_at": start, "end_at": end})
	}
	return out, rows.Err()
}

type CapacityWindow struct {
	CampID     string
	Start, End time.Time
	Guests     int
}

func (r Bookings) Overlaps(ctx context.Context, w CapacityWindow) (int, error) {
	var n int
	e := r.DB.QueryRowContext(ctx, `SELECT COALESCE(sum(guests),0) FROM bookings WHERE camp_id=? AND status IN ('pending','confirmed','checked_in') AND start_at<? AND end_at>?`, w.CampID, w.End.UTC().Format(time.RFC3339), w.Start.UTC().Format(time.RFC3339)).Scan(&n)
	return n, e
}
func (r Bookings) ActiveCount(ctx context.Context, camp string) int {
	var n int
	_ = r.DB.QueryRowContext(ctx, `SELECT count(*) FROM bookings WHERE camp_id=? AND status IN ('pending','confirmed','checked_in')`, camp).Scan(&n)
	return n
}
func (r Bookings) StatusCounts(ctx context.Context, user string) map[string]int {
	rows, e := r.DB.QueryContext(ctx, `SELECT status,count(*) FROM bookings WHERE user_id=? GROUP BY status`, user)
	if e != nil {
		return map[string]int{}
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if rows.Scan(&s, &n) == nil {
			out[s] = n
		}
	}
	return out
}
