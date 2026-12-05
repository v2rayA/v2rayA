package conf

import (
	"time"
)

var (
	Version             = "debug"
	OpenWrtUpdater      = "disabled"
	TickerUpdateGFWList *time.Ticker
)

func IsDebug() bool {
	return Version == "debug"
}
