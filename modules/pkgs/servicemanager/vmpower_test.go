// SPDX-FileCopyrightText: 2026 TII (SSRC) and the Ghaf contributors
// SPDX-License-Identifier: Apache-2.0

package servicemanager

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func fakeProc(t *testing.T, exe string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Symlink(exe, filepath.Join(dir, "exe")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/var/lib/microvms/comms-vm", filepath.Join(dir, "cwd")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCrosvmControlArgs(t *testing.T) {
	proc := fakeProc(t, "/nix/store/abc-crosvm/bin/crosvm")
	got, err := crosvmControlArgs(proc, "comms-vm", "suspend")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/nix/store/abc-crosvm/bin/crosvm", "suspend", "/var/lib/microvms/comms-vm/comms-vm.sock"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCrosvmControlArgsRejectsOtherHypervisors(t *testing.T) {
	proc := fakeProc(t, "/nix/store/abc-qemu/bin/qemu-system-x86_64")
	if _, err := crosvmControlArgs(proc, "comms-vm", "suspend"); err == nil {
		t.Fatal("expected error for non-crosvm VM")
	}
}
