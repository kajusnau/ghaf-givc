// SPDX-FileCopyrightText: 2026 TII (SSRC) and the Ghaf contributors
// SPDX-License-Identifier: Apache-2.0

package servicemanager

import (
	"strings"

	"github.com/godbus/dbus/v5"
)

func trayItem(names []string) string {
	for _, name := range names {
		if strings.HasPrefix(name, "org.kde.StatusNotifierItem.") {
			return name
		}
	}
	return ""
}

// idleReason returns why this VM must stay awake, or "" if it may be suspended.
func idleReason() (string, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return "", nil // no session bus, nothing to keep awake for
	}
	defer conn.Close()
	var names []string
	if err := conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&names); err != nil {
		return "", err
	}
	if item := trayItem(names); item != "" {
		return "tray: " + item, nil
	}
	return "", nil
}
