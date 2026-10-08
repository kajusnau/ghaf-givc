// SPDX-FileCopyrightText: 2026 TII (SSRC) and the Ghaf contributors
// SPDX-License-Identifier: Apache-2.0

package servicemanager

import "testing"

func TestTrayItem(t *testing.T) {
	if got := trayItem([]string{"org.freedesktop.DBus", ":1.4"}); got != "" {
		t.Fatalf("expected no tray item, got %q", got)
	}
	names := []string{":1.4", "org.kde.StatusNotifierWatcher", "org.kde.StatusNotifierItem.proxy_1234_1"}
	if got := trayItem(names); got != "org.kde.StatusNotifierItem.proxy_1234_1" {
		t.Fatalf("got %q", got)
	}
}
