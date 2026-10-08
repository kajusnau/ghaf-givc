// SPDX-FileCopyrightText: 2026 TII (SSRC) and the Ghaf contributors
// SPDX-License-Identifier: Apache-2.0

use std::collections::HashMap;
use std::time::{Duration, Instant};

#[derive(Default)]
struct VmIdle {
    idle_since: Option<Instant>,
    suspended: bool,
}

pub(crate) struct IdleTracker {
    delay: Duration,
    vms: HashMap<String, VmIdle>,
}

impl IdleTracker {
    pub(crate) fn new(vms: &[String], delay: Duration) -> Self {
        let vms = vms
            .iter()
            .map(|vm| (vm.clone(), VmIdle::default()))
            .collect();
        Self { delay, vms }
    }

    pub(crate) fn vms(&self) -> Vec<String> {
        self.vms.keys().cloned().collect()
    }

    pub(crate) fn tick(&mut self, vm: &str, apps: usize, now: Instant) -> bool {
        let Some(state) = self.vms.get_mut(vm) else {
            return false;
        };
        if state.suspended {
            return false;
        }
        if apps > 0 {
            state.idle_since = None;
            return false;
        }
        let since = *state.idle_since.get_or_insert(now);
        now.duration_since(since) >= self.delay
    }

    pub(crate) fn is_suspended(&self, vm: &str) -> bool {
        self.vms.get(vm).is_some_and(|s| s.suspended)
    }

    pub(crate) fn suspended(&mut self, vm: &str) {
        if let Some(state) = self.vms.get_mut(vm) {
            state.suspended = true;
            state.idle_since = None;
        }
    }

    pub(crate) fn woke(&mut self, vm: &str) {
        if let Some(state) = self.vms.get_mut(vm) {
            state.suspended = false;
            state.idle_since = None;
        }
    }

    pub(crate) fn busy(&mut self, vm: &str, now: Instant) {
        if let Some(state) = self.vms.get_mut(vm) {
            state.idle_since = Some(now);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const DELAY: Duration = Duration::from_secs(60);

    fn tracker() -> IdleTracker {
        IdleTracker::new(&["comms-vm".to_owned()], DELAY)
    }

    #[test]
    fn due_only_after_delay_with_no_apps() {
        let mut t = tracker();
        let t0 = Instant::now();
        assert!(!t.tick("comms-vm", 0, t0));
        assert!(!t.tick("comms-vm", 0, t0 + DELAY / 2));
        assert!(t.tick("comms-vm", 0, t0 + DELAY));
    }

    #[test]
    fn app_resets_timer() {
        let mut t = tracker();
        let t0 = Instant::now();
        t.tick("comms-vm", 0, t0);
        t.tick("comms-vm", 1, t0 + DELAY / 2);
        assert!(!t.tick("comms-vm", 0, t0 + DELAY));
        assert!(t.tick("comms-vm", 0, t0 + DELAY + DELAY));
    }

    #[test]
    fn untracked_and_suspended_vms_never_due() {
        let mut t = tracker();
        let t0 = Instant::now();
        assert!(!t.tick("gui-vm", 0, t0 + DELAY * 10));
        t.suspended("comms-vm");
        assert!(t.is_suspended("comms-vm"));
        assert!(!t.tick("comms-vm", 0, t0 + DELAY * 10));
    }

    #[test]
    fn woke_clears_suspend_and_restarts_timer() {
        let mut t = tracker();
        let t0 = Instant::now();
        t.suspended("comms-vm");
        t.woke("comms-vm");
        assert!(!t.is_suspended("comms-vm"));
        assert!(!t.tick("comms-vm", 0, t0));
        assert!(t.tick("comms-vm", 0, t0 + DELAY));
    }

    #[test]
    fn woke_on_non_suspended_vm_clears_timer() {
        let mut t = tracker();
        let t0 = Instant::now();
        t.tick("comms-vm", 0, t0);
        t.woke("comms-vm");
        assert!(!t.tick("comms-vm", 0, t0 + DELAY));
    }

    #[test]
    fn busy_restarts_timer_from_now() {
        let mut t = tracker();
        let t0 = Instant::now();
        t.tick("comms-vm", 0, t0);
        t.busy("comms-vm", t0 + DELAY);
        assert!(!t.tick("comms-vm", 0, t0 + DELAY + DELAY / 2));
        assert!(t.tick("comms-vm", 0, t0 + DELAY + DELAY));
    }
}
