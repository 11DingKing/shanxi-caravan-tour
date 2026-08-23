package service

import (
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"strings"
	"time"
)

type NotificationKind string

const (
	NotificationBookingCreated    NotificationKind = "booking_created"
	NotificationPaymentDue        NotificationKind = "payment_due"
	NotificationDepartureReminder NotificationKind = "departure_reminder"
	NotificationCancellation      NotificationKind = "cancellation"
	NotificationMaintenanceDue    NotificationKind = "maintenance_due"
)

type Notification struct {
	ID, UserID, BookingID, Title, Body string
	Kind                               NotificationKind
	ScheduledAt, SentAt                time.Time
	Status                             string
	Attempts                           int
}
type NotificationRules struct {
	ReminderBefore time.Duration
	PaymentBefore  time.Duration
	MaxAttempts    int
}

func DefaultNotificationRules() NotificationRules {
	return NotificationRules{ReminderBefore: 24 * time.Hour, PaymentBefore: 30 * time.Minute, MaxAttempts: 5}
}
func (n NotificationRules) ForBooking(b domain.Booking, user domain.User, now time.Time) []Notification {
	out := []Notification{}
	out = append(out, Notification{ID: fmt.Sprintf("created-%s", b.ID), UserID: user.ID, BookingID: b.ID, Title: "房车游预订已创建", Body: "您的路线预订正在等待确认。", Kind: NotificationBookingCreated, ScheduledAt: now, Status: "queued"})
	out = append(out, Notification{ID: fmt.Sprintf("depart-%s", b.ID), UserID: user.ID, BookingID: b.ID, Title: "出发提醒", Body: fmt.Sprintf("您将在 %s 出发。", b.StartAt.Format("2006-01-02 15:04")), Kind: NotificationDepartureReminder, ScheduledAt: b.StartAt.Add(-n.ReminderBefore), Status: "queued"})
	return out
}
func (n NotificationRules) ForPayment(b domain.Booking, user domain.User, now time.Time) Notification {
	return Notification{ID: "payment-" + b.ID, UserID: user.ID, BookingID: b.ID, Title: "支付提醒", Body: "请在截止时间前完成支付。", Kind: NotificationPaymentDue, ScheduledAt: now.Add(n.PaymentBefore), Status: "queued"}
}
func (n NotificationRules) Validate(x Notification) error {
	if strings.TrimSpace(x.UserID) == "" || strings.TrimSpace(x.Title) == "" {
		return domain.ErrInvalidState
	}
	if x.ScheduledAt.IsZero() {
		return domain.ErrInvalidState
	}
	if x.Attempts > n.MaxAttempts {
		return domain.ErrConflict
	}
	return nil
}
func (n NotificationRules) Retry(x *Notification, now time.Time) {
	x.Attempts++
	x.ScheduledAt = now.Add(time.Duration(x.Attempts) * 5 * time.Minute)
	x.Status = "queued"
}
func (n NotificationRules) MarkSent(x *Notification, at time.Time) { x.Status = "sent"; x.SentAt = at }
func (n NotificationRules) ShouldSend(x Notification, now time.Time) bool {
	return x.Status == "queued" && !x.ScheduledAt.After(now) && x.Attempts < n.MaxAttempts
}
