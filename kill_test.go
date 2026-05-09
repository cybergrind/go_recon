package main

import (
	"errors"
	"syscall"
	"testing"
	"time"
)

type fakeKiller struct {
	signals  []syscall.Signal
	aliveSeq []bool // pulled in order; true means "still alive"
}

func (f *fakeKiller) signal(_ int, sig syscall.Signal) error {
	f.signals = append(f.signals, sig)
	return nil
}

func (f *fakeKiller) alive(_ int) bool {
	if len(f.aliveSeq) == 0 {
		return false
	}
	v := f.aliveSeq[0]
	f.aliveSeq = f.aliveSeq[1:]
	return v
}

func TestKillProcess_TermStopsImmediately(t *testing.T) {
	f := &fakeKiller{aliveSeq: []bool{false}}
	killProcess(f, 1234, time.Millisecond, 5)
	if len(f.signals) != 1 || f.signals[0] != syscall.SIGTERM {
		t.Fatalf("expected SIGTERM only, got %v", f.signals)
	}
}

func TestKillProcess_EscalatesToSIGKILL(t *testing.T) {
	// Stays alive for every poll → must escalate.
	f := &fakeKiller{aliveSeq: []bool{true, true, true, true, true, true}}
	killProcess(f, 1234, time.Microsecond, 3)
	if len(f.signals) != 2 {
		t.Fatalf("expected 2 signals, got %v", f.signals)
	}
	if f.signals[0] != syscall.SIGTERM || f.signals[1] != syscall.SIGKILL {
		t.Fatalf("expected SIGTERM then SIGKILL, got %v", f.signals)
	}
}

func TestKillProcess_NoEscalateIfDiesAfterTerm(t *testing.T) {
	// Alive for two polls then exits before retries are exhausted.
	f := &fakeKiller{aliveSeq: []bool{true, true, false}}
	killProcess(f, 1234, time.Microsecond, 5)
	if len(f.signals) != 1 || f.signals[0] != syscall.SIGTERM {
		t.Fatalf("expected only SIGTERM, got %v", f.signals)
	}
}

type errKiller struct{ called int }

func (e *errKiller) signal(_ int, _ syscall.Signal) error { e.called++; return errors.New("denied") }
func (e *errKiller) alive(_ int) bool                     { return false }

func TestKillProcess_SignalErrorIsTolerated(t *testing.T) {
	// killProcess must not panic if the kernel rejects the signal (eg. ESRCH).
	e := &errKiller{}
	killProcess(e, 1234, time.Microsecond, 1)
	if e.called == 0 {
		t.Fatalf("signal was never attempted")
	}
}
