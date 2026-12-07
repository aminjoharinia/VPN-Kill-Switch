package main

import (
	"fyne.io/systray"
	"github.com/godbus/dbus/v5"
)

// runTray starts the tray item beside the window's GTK loop. On Linux the
// item is a D-Bus object, so it has no thread of its own to look after.
func runTray(onReady func()) (end func()) {
	start, end := systray.RunWithExternalLoop(onReady, func() {})
	start()
	return end
}

// trayAvailable reports whether a panel is listening for tray items. On a
// desktop without one, hiding the window on close would leave the app
// running with no way back to it short of launching it again.
func trayAvailable() bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	var owned bool
	err = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").Store(&owned)
	return err == nil && owned
}

// trayImage is the icon as the tray takes it: a StatusNotifierItem takes
// the PNG as it is.
func trayImage(png []byte) []byte { return png }
