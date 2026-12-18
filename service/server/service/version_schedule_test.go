package service

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/v2rayA/v2rayA/db/configure"
)

func TestVersionSchedule(t *testing.T) {
	now := time.Date(2026, 12, 5, 3, 0, 0, 0, time.Local)
	for expr, want := range map[string]time.Duration{"": 168 * time.Hour, "0 3 * * *": 24 * time.Hour, "0 3 * * 1": 48 * time.Hour, "*/15 * * * *": 15 * time.Minute} {
		next, err := NextVersionCheck(configure.VersionSchedule{Cron: expr}, now)
		if err != nil || next.Sub(now) != want {
			t.Errorf("%q: %v, %v", expr, next, err)
		}
	}
	for _, expr := range []string{"@daily", "0 0 3 * * *", "60 3 * * *", "0 24 * * *", "0 0 31 2 *", "TZ=UTC 0 3 * * *", "   "} {
		if _, err := NextVersionCheck(configure.VersionSchedule{Cron: expr}, now); err == nil {
			t.Errorf("accepted %q", expr)
		}
	}
}

func TestVersionScheduleWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := configure.VersionSchedule{Enabled: true, Startup: true}
		changed := make(chan struct{}, 1)
		defer close(changed)
		var calls atomic.Int32
		go runVersionChecks(func() (configure.VersionSchedule, error) { return s, nil }, changed, func() { calls.Add(1) })
		expect := func(want int32) {
			t.Helper()
			synctest.Wait()
			if calls.Load() != want {
				t.Fatalf("at %s: got %d checks, want %d", time.Now(), calls.Load(), want)
			}
		}
		expect(1)
		time.Sleep(6 * 24 * time.Hour)
		changed <- struct{}{} // saving an unchanged default must not postpone the check
		expect(1)
		time.Sleep(24 * time.Hour)
		expect(2)
		s.Cron = "*/5 * * * *"
		changed <- struct{}{}
		expect(2)
		time.Sleep(5 * time.Minute)
		expect(3)
		s.Enabled = false
		changed <- struct{}{}
		expect(3)
		time.Sleep(8 * 24 * time.Hour)
		expect(3)
		s.Enabled = true
		changed <- struct{}{}
		expect(3)
		time.Sleep(5 * time.Minute)
		expect(4)
	})
}

func TestVersionScheduleNoStartup(t *testing.T) {
	for _, s := range []configure.VersionSchedule{{Enabled: true, Cron: "0 3 * * *"}, {Startup: true}} {
		changed := make(chan struct{})
		close(changed)
		runVersionChecks(func() (configure.VersionSchedule, error) { return s, nil }, changed, func() { t.Errorf("unexpected startup check: %+v", s) })
	}
}

func TestBusyVersionCheck(t *testing.T) {
	if !checking.CompareAndSwap(false, true) {
		t.Fatal("unexpected running check")
	}
	defer checking.Store(false)
	if _, _, err := CheckUpdate(); err == nil || err.Error() != "update check in progress" {
		t.Fatalf("overlapping check: %v", err)
	}
}
