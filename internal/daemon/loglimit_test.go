package daemon

import (
	"testing"
	"time"
)

func TestLogLimit(t *testing.T) {
	now := time.Unix(1000, 0)
	l := &logLimit{max: 2, window: time.Minute, now: func() time.Time { return now }}
	for i, want := range []bool{true, true, false, false, false} {
		if ok, d := l.allow(); ok != want || d != 0 {
			t.Fatalf("message %d: allow = %v, %d", i, ok, d)
		}
	}
	now = now.Add(time.Minute)
	if ok, d := l.allow(); !ok || d != 3 {
		t.Fatalf("next window: allow = %v, %d, want true, 3", ok, d)
	}
	if ok, d := l.allow(); !ok || d != 0 {
		t.Fatalf("second in window: allow = %v, %d", ok, d)
	}
}
