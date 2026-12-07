package v2ray

import (
	"errors"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v3/mem"
	"github.com/v2rayA/v2rayA/db/configure"
)

func TestRecoveryMemory(t *testing.T) {
	for _, tc := range []struct {
		available uint64
		ok        bool
	}{{0, false}, {32<<20 - 1, false}, {32 << 20, true}} {
		if (checkRecoveryMemory(&mem.VirtualMemoryStat{Available: tc.available}, nil) == nil) != tc.ok {
			t.Fatalf("available %d", tc.available)
		}
	}
	if checkRecoveryMemory(nil, errors.New("unavailable")) == nil {
		t.Fatal("unknown memory allowed")
	}
}

// Use the real exit handler but stop its timers before advancing to another crash.
func crashCore(t *testing.T, m *CoreProcessManager, enabled bool, uptime time.Duration) {
	t.Helper()
	s := configure.NewSetting()
	s.AutoRestartCore = enabled
	p := &Process{template: &Template{Setting: s}, done: make(chan struct{})}
	close(p.done)
	m.p = p
	if uptime > 0 {
		m.recovery.started = time.Now().Add(-uptime)
	}
	m.handleUnexpectedStop(p)
	if m.recovery.timer != nil {
		m.recovery.timer.Stop()
	}
}

func TestRecoveryOptIn(t *testing.T) {
	if configure.NewSetting().AutoRestartCore {
		t.Fatal("recovery enabled by default")
	}
	for _, tc := range []struct {
		name                       string
		enabled, testing, shutdown bool
		uptime                     time.Duration
	}{
		{"disabled", false, false, false, time.Second},
		{"temporary probe", true, true, false, time.Second},
		{"shutdown", true, false, true, time.Second},
		{"startup not committed", true, false, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &CoreProcessManager{testing: tc.testing}
			if tc.shutdown {
				m.MarkShuttingDown()
			}
			crashCore(t, m, tc.enabled, tc.uptime)
			if m.recovery.timer != nil {
				t.Fatal("unexpected retry")
			}
		})
	}
}

func TestRecoveryBudget(t *testing.T) {
	if retryDelays != [4]time.Duration{5 * time.Second, 15 * time.Second, 30 * time.Second, 60 * time.Second} {
		t.Fatal(retryDelays)
	}
	var m CoreProcessManager
	for i := range retryDelays {
		crashCore(t, &m, true, time.Second)
		if m.recovery.timer == nil || m.recovery.attempts != i+1 {
			t.Fatal("wrong attempt", i)
		}
		m.recovery.timer = nil // a successful retry kept running briefly
	}
	crashCore(t, &m, true, time.Second)
	if m.recovery.timer != nil {
		t.Fatal("retry budget exceeded")
	}
	crashCore(t, &m, true, 5*time.Minute)
	if m.recovery.timer == nil || m.recovery.attempts != 1 {
		t.Fatal("stable run did not reset budget")
	}
	stale := m.recovery.timer
	m.Stop(true)
	if m.recovery.timer != nil || m.recovery.attempts != 0 {
		t.Fatal("manual stop left recovery armed")
	}
	crashCore(t, &m, true, time.Second)
	current := m.recovery.timer
	m.retryCore(stale)
	if m.recovery.timer != current || m.recovery.attempts != 1 {
		t.Fatal("stale callback changed recovery")
	}
	m.CancelRecovery()
	m.retryCore(current)
	if m.recovery.timer != nil || m.Running() {
		t.Fatal("canceled retry restarted the core")
	}
}
