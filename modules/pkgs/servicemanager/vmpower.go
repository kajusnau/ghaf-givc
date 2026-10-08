// SPDX-FileCopyrightText: 2026 TII (SSRC) and the Ghaf contributors
// SPDX-License-Identifier: Apache-2.0

package servicemanager

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func crosvmControlArgs(procDir, vmName, action string) ([]string, error) {
	exe, err := os.Readlink(filepath.Join(procDir, "exe"))
	if err != nil {
		return nil, err
	}
	if filepath.Base(exe) != "crosvm" {
		return nil, fmt.Errorf("%s is not running on crosvm", vmName)
	}
	cwd, err := os.Readlink(filepath.Join(procDir, "cwd"))
	if err != nil {
		return nil, err
	}
	return []string{exe, action, filepath.Join(cwd, vmName+".sock")}, nil
}

// ControlVm runs `crosvm suspend|resume` against the running VM's control socket.
func (c *SystemdController) ControlVm(ctx context.Context, vmName, action string) error {
	unit := "microvm@" + vmName + ".service"
	if !c.IsUnitWhitelisted(unit) {
		return fmt.Errorf("unit %s is not whitelisted", unit)
	}
	props, err := c.getUnitProperties(ctx, unit)
	if err != nil {
		return err
	}
	pid, ok := props["MainPID"].(uint32)
	if !ok || pid == 0 {
		return fmt.Errorf("%s is not running", unit)
	}
	args, err := crosvmControlArgs(fmt.Sprintf("/proc/%d", pid), vmName, action)
	if err != nil {
		return err
	}
	if out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput(); err != nil {
		return fmt.Errorf("crosvm %s %s: %w: %s", action, vmName, err, out)
	}
	return nil
}
