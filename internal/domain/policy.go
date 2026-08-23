package domain

import "time"

func ValidWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() || !end.After(start) {
		return ErrInvalidState
	}
	if start.Before(time.Now().Add(-5 * time.Minute)) {
		return ErrInvalidState
	}
	return nil
}
func Allowed(role Role, action string) bool {
	if role == RoleAdmin {
		return true
	}
	if role == RoleOperator {
		return action != "publish-route" && action != "archive-route"
	}
	return action == "create-booking" || action == "view-booking" || action == "cancel-booking"
}
