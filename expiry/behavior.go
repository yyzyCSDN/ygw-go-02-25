package expiry

import (
	"time"
)

type Session struct{ CreatedAt, LastSeen time.Time }

func Expired(value Session, now time.Time, idle time.Duration) bool {
	anchor := value.LastSeen
	if anchor.IsZero() {
		anchor = value.CreatedAt
	}
	return now.Sub(anchor) >= idle
}
