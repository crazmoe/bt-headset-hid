package daemon

import "time"

// logLimit lets at most max messages per window through, so that a headset
// sending garbage cannot fill the journal. It is not safe for concurrent use.
type logLimit struct {
	max    int
	window time.Duration
	now    func() time.Time

	start   time.Time
	n       int // messages let through in this window
	dropped int // messages held back since the last one let through
}

// allow reports whether to log a message now, and how many were held back
// before it.
func (l *logLimit) allow() (ok bool, dropped int) {
	t := l.now()
	if l.start.IsZero() || t.Sub(l.start) >= l.window {
		l.start, l.n = t, 0
	}
	if l.n >= l.max {
		l.dropped++
		return false, 0
	}
	l.n++
	dropped, l.dropped = l.dropped, 0
	return true, dropped
}
