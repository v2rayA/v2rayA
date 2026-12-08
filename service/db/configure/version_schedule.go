package configure

import "github.com/v2rayA/v2rayA/db"

// An empty Cron preserves the elapsed seven-day interval.
type VersionSchedule struct {
	Enabled bool   `json:"enabled"`
	Startup bool   `json:"startup"`
	Cron    string `json:"cron"`
}

func GetVersionSchedule() (VersionSchedule, error) {
	var s VersionSchedule
	found, err := getRecoveryState("versionSchedule", &s)
	if !found && err == nil {
		s = VersionSchedule{Enabled: true, Startup: true}
	}
	return s, err
}

func SetVersionSchedule(s VersionSchedule) error {
	return db.Set("system", "versionSchedule", s)
}
