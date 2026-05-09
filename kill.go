package main

import (
	"syscall"
	"time"
)

// killer abstracts the syscalls used by killProcess so tests don't have to
// spawn real processes.
type killer interface {
	signal(pid int, sig syscall.Signal) error
	alive(pid int) bool
}

// killProcess sends SIGTERM, polls up to `tries` times waiting `step` between
// each poll, and escalates to SIGKILL if the process is still alive.
// Errors from signal() are intentionally swallowed — a missing PID (ESRCH)
// just means the process is already gone.
func killProcess(k killer, pid int, step time.Duration, tries int) {
	_ = k.signal(pid, syscall.SIGTERM)
	for i := 0; i < tries; i++ {
		time.Sleep(step)
		if !k.alive(pid) {
			return
		}
	}
	_ = k.signal(pid, syscall.SIGKILL)
}

// realKiller is the production implementation. It calls syscall.Kill and
// uses kill(0) to probe liveness — both safe even from a non-root user
// against processes the user owns.
type realKiller struct{}

func (realKiller) signal(pid int, sig syscall.Signal) error {
	return syscall.Kill(pid, sig)
}

func (realKiller) alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
