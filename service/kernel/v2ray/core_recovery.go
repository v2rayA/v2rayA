package v2ray

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/mem"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/pkg/util/log"
)

// ConfigurationMu serializes recovery with API writes and subscription automation.
var ConfigurationMu sync.Mutex

var retryDelays = [...]time.Duration{5 * time.Second, 15 * time.Second, 30 * time.Second, time.Minute}

// All fields are protected by CoreProcessManager.mu. Only a committed start
// earns a new retry budget, and only after five minutes without a crash.
type coreRecovery struct {
	started  time.Time
	attempts int
	timer    *recoveryTimer
}

type recoveryTimer struct{ *time.Timer }

func (r *coreRecovery) cancel() {
	if r.timer != nil {
		r.timer.Stop()
	}
	*r = coreRecovery{}
}

func (m *CoreProcessManager) CancelRecovery() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recovery.cancel()
}

func (m *CoreProcessManager) scheduleRecoveryLocked() {
	r := &m.recovery
	if m.shuttingDown.Load() || m.testing || r.timer != nil {
		return
	}
	if r.attempts >= len(retryDelays) {
		log.Warn("core recovery stopped after %d attempts", r.attempts)
		return
	}
	delay := retryDelays[r.attempts]
	r.attempts++
	log.Warn("core recovery attempt %d in %s", r.attempts, delay)
	// A stopped timer may already be waiting for the configuration lock.
	// Compare identity under mu before doing any work.
	timer := new(recoveryTimer)
	timer.Timer = time.AfterFunc(delay, func() {
		ConfigurationMu.Lock()
		defer ConfigurationMu.Unlock()
		m.retryCore(timer)
	})
	r.timer = timer
}

func (m *CoreProcessManager) retryCore(timer *recoveryTimer) {
	m.mu.Lock()
	if m.recovery.timer != timer || m.shuttingDown.Load() || m.p != nil || m.testing {
		m.mu.Unlock()
		return
	}
	m.mu.Unlock()
	if !configure.GetSettingNotNil().AutoRestartCore {
		m.CancelRecovery()
		return
	}
	err := checkRecoveryMemory(mem.VirtualMemory())
	if err == nil {
		var tmpl *Template
		tmpl, err = NewTemplateFromConnectedServers(nil)
		if errors.Is(err, NoConnectedServerErr) {
			m.CancelRecovery()
			return
		}
		if err == nil {
			err = m.start(tmpl, timer)
		}
	}
	if err != nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.recovery.timer == timer {
			log.Warn("core recovery failed: %v", err)
			m.recovery.timer = nil
			m.scheduleRecoveryLocked()
		}
	}
}

func checkRecoveryMemory(stat *mem.VirtualMemoryStat, err error) error {
	if err != nil {
		return fmt.Errorf("cannot check available memory: %w", err)
	}
	if stat.Available < 32<<20 {
		return fmt.Errorf("only %d MiB available, need 32 MiB", stat.Available>>20)
	}
	return nil
}
