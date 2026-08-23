package domain

import "time"

type EventType string

const (
	EventBookingCreated   EventType = "booking.created"
	EventBookingConfirmed EventType = "booking.confirmed"
	EventBookingCancelled EventType = "booking.cancelled"
	EventCheckinCompleted EventType = "checkin.completed"
	EventPaymentCaptured  EventType = "payment.captured"
)

type Event struct {
	ID                           string
	Type                         EventType
	EntityID, ActorID, RequestID string
	Payload                      map[string]string
	OccurredAt                   time.Time
	Attempts                     int
	Published                    bool
}

func (e Event) Retryable() bool { return e.Attempts < 5 && !e.Published }
func (e *Event) MarkAttempt()   { e.Attempts++ }
func (e *Event) Publish()       { e.Published = true }
