package dbusauth

import (
	"errors"
	"os"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"

	"github.com/crazmoe/bt-headset-hid/internal/dbustest"
)

func TestAllowed(t *testing.T) {
	uids := map[string]uint32{":1.1": 0, ":1.2": 1000, ":1.3": 1001}
	c := &Checker{
		UID: func(s string) (uint32, error) {
			if uid, ok := uids[s]; ok {
				return uid, nil
			}
			return 0, errors.New("no such name")
		},
		ActiveUID: func() (uint32, error) { return 1000, nil },
		Logf:      t.Logf,
	}
	for sender, want := range map[dbus.Sender]bool{
		":1.1": true,  // root
		":1.2": true,  // the user at the computer
		":1.3": false, // another user
		":1.9": false, // gone
	} {
		if got := c.Allowed(sender); got != want {
			t.Errorf("Allowed(%s) = %v", sender, got)
		}
	}
	// Without logind only root.
	c.ActiveUID = func() (uint32, error) { return 0, errors.New("no logind") }
	if c.Allowed(":1.2") || !c.Allowed(":1.1") {
		t.Error("without logind: want only root")
	}
}

func TestNew(t *testing.T) {
	addr := dbustest.Bus(t)
	logind := dbustest.Connect(t, addr)
	session := dbus.ObjectPath("/org/freedesktop/login1/session/_32")
	if _, err := prop.Export(logind, seat0, prop.Map{ifaceSeat: {
		"ActiveSession": {Value: sessionRef{"2", session}},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := prop.Export(logind, session, prop.Map{ifaceSess: {
		"User": {Value: userRef{4242, "/org/freedesktop/login1/user/_4242"}},
	}}); err != nil {
		t.Fatal(err)
	}
	if r, err := logind.RequestName(login1, 0); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("RequestName: %v %v", r, err)
	}

	conn := dbustest.Connect(t, addr)
	c := New(conn, t.Logf)
	if uid, err := c.ActiveUID(); err != nil || uid != 4242 {
		t.Fatalf("ActiveUID = %d, %v", uid, err)
	}
	uid, err := c.UID(conn.Names()[0])
	if err != nil || uid != uint32(os.Getuid()) {
		t.Fatalf("UID = %d, %v", uid, err)
	}
	// The test runs as root or as a user other than 4242.
	if got := c.Allowed(dbus.Sender(conn.Names()[0])); got != (os.Getuid() == 0) {
		t.Errorf("Allowed(self) = %v", got)
	}
}
