package expiry

import (
	"testing"
	"time"
)

func TestRegressionBehavior(t *testing.T) {
	now := time.Unix(1000, 0)
	value := Session{CreatedAt: now.Add(-time.Hour), LastSeen: now.Add(-time.Second)}
	if Expired(value, now, time.Minute) {
		t.Fatal("recently active session expired")
	}
}
