package domain

import (
	"testing"
	"time"
)

func TestBookingTransitions(t *testing.T) {
	cases := []struct {
		a, b BookingStatus
		ok   bool
	}{{BookingPending, BookingConfirmed, true}, {BookingPending, BookingCheckedIn, false}, {BookingConfirmed, BookingCheckedIn, true}, {BookingCheckedIn, BookingCompleted, true}, {BookingCompleted, BookingCancelled, false}}
	for _, c := range cases {
		if CanTransitionBooking(c.a, c.b) != c.ok {
			t.Fatalf("%s to %s", c.a, c.b)
		}
	}
}
func TestRouteTransitions(t *testing.T) {
	if !CanTransitionRoute(RouteDraft, RoutePublished) {
		t.Fatal("draft route should publish")
	}
	if CanTransitionRoute(RouteDraft, RouteArchived) {
		t.Fatal("draft route cannot archive")
	}
}
func TestWindowValidation(t *testing.T) {
	now := time.Now()
	if ValidWindow(now.Add(time.Hour), now.Add(2*time.Hour)) != nil {
		t.Fatal("future window rejected")
	}
	if ValidWindow(now, now.Add(-time.Hour)) == nil {
		t.Fatal("reverse window accepted")
	}
}
func TestRoles(t *testing.T) {
	if Allowed(RoleTraveler, "publish-route") {
		t.Fatal("traveler route publish")
	}
	if Allowed(RoleTraveler, "archive-route") {
		t.Fatal("traveler archive")
	}
	if !Allowed(RoleAdmin, "archive-route") {
		t.Fatal("admin archive")
	}
}
