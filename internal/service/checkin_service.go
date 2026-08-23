package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Checkins struct {
	DB       *store.TxRunner
	Bookings store.Bookings
	Audits   store.Audits
}

func (s Checkins) CheckIn(ctx context.Context, id string, operator domain.User, notes, requestID string) (domain.Checkin, error) {
	if operator.Role == domain.RoleTraveler {
		return domain.Checkin{}, domain.ErrUnauthorized
	}
	b, e := s.Bookings.Get(ctx, id)
	if e != nil {
		return domain.Checkin{}, e
	}
	if b.Status != domain.BookingConfirmed {
		return domain.Checkin{}, domain.ErrInvalidState
	}
	c := domain.Checkin{ID: "ci-" + b.ID, BookingID: b.ID, OperatorID: operator.ID, Status: "checked_in", CheckedAt: time.Now(), Notes: notes}
	audit := domain.Audit{ActorID: operator.ID, EntityType: "booking", EntityID: b.ID, Action: "check-in", Outcome: "success", RequestID: requestID, Detail: notes, CreatedAt: time.Now()}
	e = s.DB.With(ctx, func(tx *sql.Tx) error {
		if e := s.Bookings.Transition(ctx, tx, b.ID, b.Status, domain.BookingCheckedIn, b.Version); e != nil {
			return e
		}
		return nil
	})
	if e != nil {
		return c, fmt.Errorf("check in: %w", e)
	}
	if e = s.Audits.RecordStandalone(ctx, audit); e != nil {
		return c, fmt.Errorf("check in audit: %w", e)
	}
	return c, nil
}
