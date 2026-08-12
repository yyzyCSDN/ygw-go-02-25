package expiry

import (
	"testing"
	"time"
)

func TestExpiredOld(t *testing.T) {
	now := time.Unix(100, 0)
	if !Expired(Session{CreatedAt: now.Add(-time.Hour)}, now, time.Minute) {
		t.Fatal("old session active")
	}
}
