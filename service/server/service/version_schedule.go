package service

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/pkg/util/log"
)

var scheduleChanged = make(chan struct{}, 1)
var versionParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

// On minimal OpenWrt images libc reads /etc/TZ even when Go has no zoneinfo.
var routerClock = sync.OnceValue(func() bool {
	_, err := os.Stat("/etc/openwrt_release")
	return err == nil && (time.Local.String() == "UTC" || time.Local.String() == "Local")
})

func VersionCheckTime() time.Time {
	now := time.Now()
	if routerClock() {
		if b, err := exec.Command("date", "+%Z %z").Output(); err == nil {
			fields := strings.Fields(string(b))
			if len(fields) == 2 {
				if z, err := time.Parse("-0700", fields[1]); err == nil {
					_, offset := z.Zone()
					return now.In(time.FixedZone(fields[0], offset))
				}
			}
		}
	}
	return now
}

func NextVersionCheck(s configure.VersionSchedule, now time.Time) (time.Time, error) {
	if s.Cron == "" {
		return now.Add(7 * 24 * time.Hour), nil
	}
	if len(s.Cron) <= 128 && len(strings.Fields(s.Cron)) == 5 && !strings.Contains(s.Cron, "=") {
		if plan, err := versionParser.Parse(s.Cron); err == nil {
			if next := plan.Next(now); !next.IsZero() {
				return next, nil
			}
		}
	}
	return time.Time{}, errors.New("invalid version check schedule")
}

func SaveVersionSchedule(s configure.VersionSchedule) error {
	if err := configure.SetVersionSchedule(s); err != nil {
		return err
	}
	select {
	case scheduleChanged <- struct{}{}:
	default:
	}
	return nil
}

// One worker owns the timer. Editing a schedule never counts as a service start.
func RunVersionChecks() {
	runVersionChecks(configure.GetVersionSchedule, scheduleChanged, func() {
		if _, _, err := CheckUpdate(); err != nil {
			log.Warn("[VersionCheck] %v", err)
		}
	})
}

func runVersionChecks(load func() (configure.VersionSchedule, error), changed <-chan struct{}, check func()) {
	var active configure.VersionSchedule
	var due <-chan time.Time
	var timer *time.Timer
	startup := true
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		s, err := load()
		if err != nil {
			log.Warn("[VersionCheck] %v", err)
			s = configure.VersionSchedule{}
		}
		if s != active || due == nil {
			if timer != nil {
				timer.Stop()
				due = nil
			}
			active = s
			if s.Enabled {
				next, err := NextVersionCheck(s, VersionCheckTime())
				if err != nil {
					log.Warn("[VersionCheck] %v", err)
				} else {
					timer = time.NewTimer(time.Until(next))
					due = timer.C
					if startup && s.Startup {
						check()
					}
				}
			}
		}
		startup = false
		select {
		case _, ok := <-changed:
			if !ok {
				return
			}
		case <-due:
			due = nil
			if current, err := load(); err == nil && current == active {
				check()
			}
		}
	}
}
