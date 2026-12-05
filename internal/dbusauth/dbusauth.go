// Package dbusauth decides who may use the call functions the daemon offers
// on the system bus: root and the user of the active session on seat0, the
// one sitting at the computer. PipeWire runs as that user. The D-Bus policy
// lets every local user reach the daemon, so without this check another user
// could answer calls or take the headset's microphone.
package dbusauth

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

const (
	login1    = "org.freedesktop.login1"
	seat0     = dbus.ObjectPath("/org/freedesktop/login1/seat/seat0")
	ifaceSeat = login1 + ".Seat"
	ifaceSess = login1 + ".Session"
)

// Checker answers Allowed for the callers of one connection.
type Checker struct {
	// UID returns the Unix user of a bus name.
	UID func(sender string) (uint32, error)
	// ActiveUID returns the user of the active session on seat0.
	ActiveUID func() (uint32, error)
	// Logf, if set, is told about refused callers.
	Logf func(format string, args ...any)
}

// New returns a Checker that asks the bus and systemd-logind over conn.
func New(conn *dbus.Conn, logf func(string, ...any)) *Checker {
	return &Checker{
		UID: func(sender string) (uint32, error) {
			var uid uint32
			err := conn.BusObject().Call("org.freedesktop.DBus.GetConnectionUnixUser", 0, sender).Store(&uid)
			return uid, err
		},
		ActiveUID: func() (uint32, error) { return activeUID(conn) },
		Logf:      logf,
	}
}

// Allowed reports whether sender runs as root or as the user of the active
// session on seat0. When logind cannot tell, only root is allowed.
func (c *Checker) Allowed(sender dbus.Sender) bool {
	uid, err := c.UID(string(sender))
	if err != nil {
		c.logf("refused %s: unknown user: %v", sender, err)
		return false
	}
	if uid == 0 {
		return true
	}
	active, err := c.ActiveUID()
	if err != nil {
		c.logf("refused %s (uid %d): no active session: %v", sender, uid, err)
		return false
	}
	if uid != active {
		c.logf("refused %s: uid %d is not the user of the active session (%d)", sender, uid, active)
		return false
	}
	return true
}

func (c *Checker) logf(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

// sessionRef and userRef are the D-Bus types (so) and (uo) logind uses
// for references.
type sessionRef struct {
	ID   string
	Path dbus.ObjectPath
}

type userRef struct {
	UID  uint32
	Path dbus.ObjectPath
}

func activeUID(conn *dbus.Conn) (uint32, error) {
	v, err := conn.Object(login1, seat0).GetProperty(ifaceSeat + ".ActiveSession")
	if err != nil {
		return 0, err
	}
	var s sessionRef
	if err := dbus.Store([]any{v.Value()}, &s); err != nil {
		return 0, fmt.Errorf("ActiveSession: %w", err)
	}
	if s.ID == "" || !s.Path.IsValid() || s.Path == "/" {
		return 0, fmt.Errorf("no active session on seat0")
	}
	v, err = conn.Object(login1, s.Path).GetProperty(ifaceSess + ".User")
	if err != nil {
		return 0, err
	}
	var u userRef
	if err := dbus.Store([]any{v.Value()}, &u); err != nil {
		return 0, fmt.Errorf("session user: %w", err)
	}
	return u.UID, nil
}
