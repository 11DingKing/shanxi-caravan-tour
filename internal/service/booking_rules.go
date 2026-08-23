package service

import (
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sort"
	"strings"
	"time"
)

type BookingRules struct {
	MaxGuests      int
	MinimumLead    time.Duration
	MaximumStay    time.Duration
	AllowedRegions map[string]bool
}

func DefaultBookingRules() BookingRules {
	return BookingRules{MaxGuests: 8, MinimumLead: 30 * time.Minute, MaximumStay: 14 * 24 * time.Hour, AllowedRegions: map[string]bool{"Shanxi": true, "Taiyuan": true, "Datong": true, "Jincheng": true}}
}
func (r BookingRules) ValidateRoute(region string) error {
	if strings.TrimSpace(region) == "" {
		return fmt.Errorf("region required: %w", domain.ErrInvalidState)
	}
	if len(r.AllowedRegions) > 0 && !r.AllowedRegions[region] {
		return fmt.Errorf("region not supported: %w", domain.ErrInvalidState)
	}
	return nil
}
func (r BookingRules) ValidateGuests(n int) error {
	if n < 1 || n > r.MaxGuests {
		return fmt.Errorf("guest count %d outside 1..%d: %w", n, r.MaxGuests, domain.ErrInvalidState)
	}
	return nil
}
func (r BookingRules) ValidateWindow(start, end, now time.Time) error {
	if !end.After(start) {
		return fmt.Errorf("end before start: %w", domain.ErrInvalidState)
	}
	if start.Before(now.Add(r.MinimumLead)) {
		return fmt.Errorf("lead time too short: %w", domain.ErrInvalidState)
	}
	if end.Sub(start) > r.MaximumStay {
		return fmt.Errorf("stay too long: %w", domain.ErrInvalidState)
	}
	return nil
}
func (r BookingRules) ValidateKey(key string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("idempotency key required: %w", domain.ErrInvalidState)
	}
	if len(key) > 120 {
		return fmt.Errorf("idempotency key too long: %w", domain.ErrInvalidState)
	}
	return nil
}
func (r BookingRules) ValidateVehicle(vehicle string, required bool) error {
	if required && strings.TrimSpace(vehicle) == "" {
		return fmt.Errorf("vehicle required: %w", domain.ErrInvalidState)
	}
	return nil
}
func (r BookingRules) Validate(route string, n int, key, vehicle string, start, end, now time.Time) error {
	checks := []error{r.ValidateRoute(route), r.ValidateGuests(n), r.ValidateWindow(start, end, now), r.ValidateKey(key), r.ValidateVehicle(vehicle, false)}
	for _, e := range checks {
		if e != nil {
			return e
		}
	}
	return nil
}
func (r BookingRules) Reason(e error) string {
	if e == nil {
		return "valid"
	}
	if strings.Contains(e.Error(), "lead") {
		return "lead_time"
	}
	if strings.Contains(e.Error(), "guest") {
		return "guest_limit"
	}
	if strings.Contains(e.Error(), "region") {
		return "region"
	}
	if strings.Contains(e.Error(), "stay") {
		return "duration"
	}
	if strings.Contains(e.Error(), "key") {
		return "idempotency"
	}
	return "invalid"
}
func (r BookingRules) NormalizeRegion(region string) string {
	region = strings.TrimSpace(region)
	if region == "" {
		return ""
	}
	return strings.ToUpper(region[:1]) + strings.ToLower(region[1:])
}
func (r BookingRules) NormalizeKey(key string) string { return strings.TrimSpace(key) }
func (r BookingRules) Describe() map[string]any {
	return map[string]any{"max_guests": r.MaxGuests, "minimum_lead": r.MinimumLead.String(), "maximum_stay": r.MaximumStay.String(), "regions": len(r.AllowedRegions)}
}
func (r BookingRules) IsPeak(t time.Time) bool {
	return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
}
func (r BookingRules) NightCount(start, end time.Time) int {
	n := int(end.Sub(start) / (24 * time.Hour))
	if end.After(start.Add(time.Duration(n) * 24 * time.Hour)) {
		n++
	}
	return n
}
func (r BookingRules) EstimateGuests(campCapacity, occupied int64, n int) bool {
	return campCapacity-occupied >= int64(n)
}
func (r BookingRules) CanCancel(status domain.BookingStatus, at, start time.Time) bool {
	if status != domain.BookingPending && status != domain.BookingConfirmed {
		return false
	}
	return start.Sub(at) >= r.MinimumLead
}
func (r BookingRules) CanConfirm(status domain.BookingStatus, payment domain.PaymentStatus) bool {
	return status == domain.BookingPending && payment == domain.PaymentCaptured
}
func (r BookingRules) CanCheckIn(status domain.BookingStatus, now, start, end time.Time) bool {
	return status == domain.BookingConfirmed && !now.Before(start.Add(-2*time.Hour)) && now.Before(end)
}
func (r BookingRules) CanComplete(status domain.BookingStatus, now, end time.Time) bool {
	return status == domain.BookingCheckedIn && !now.Before(end)
}
func (r BookingRules) StatusLabel(s domain.BookingStatus) string {
	switch s {
	case domain.BookingPending:
		return "待确认"
	case domain.BookingConfirmed:
		return "已确认"
	case domain.BookingCheckedIn:
		return "已入营"
	case domain.BookingCompleted:
		return "已完成"
	case domain.BookingCancelled:
		return "已取消"
	case domain.BookingExpired:
		return "已过期"
	}
	return "未知"
}
func (r BookingRules) PaymentLabel(s domain.PaymentStatus) string {
	switch s {
	case domain.PaymentPending:
		return "待支付"
	case domain.PaymentCaptured:
		return "已支付"
	case domain.PaymentFailed:
		return "支付失败"
	case domain.PaymentRefunded:
		return "已退款"
	}
	return "未知"
}
func (r BookingRules) SortStatuses(xs []domain.BookingStatus) []domain.BookingStatus {
	order := map[domain.BookingStatus]int{domain.BookingPending: 1, domain.BookingConfirmed: 2, domain.BookingCheckedIn: 3, domain.BookingCompleted: 4, domain.BookingCancelled: 5, domain.BookingExpired: 6}
	sort.SliceStable(xs, func(i, j int) bool { return order[xs[i]] < order[xs[j]] })
	return xs
}
