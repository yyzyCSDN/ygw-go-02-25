package expiry

import (
	"time"
)

type Session struct{ CreatedAt, LastSeen time.Time }

func Expired(value Session, now time.Time, idle time.Duration) bool {
	return now.Sub(value.CreatedAt) >= idle
}
