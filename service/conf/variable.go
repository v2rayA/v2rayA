package conf

import (
	"time"
)

var (
	Version             = "debug"
	TickerUpdateGFWList *time.Ticker
)

func IsDebug() bool {
	return Version == "debug"
}
