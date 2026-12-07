package service

import (
	"time"

	"github.com/v2rayA/v2rayA/kernel/v2ray"
)

var ConfigurationMu = &v2ray.ConfigurationMu

type subscriptionProbeResult struct {
	latency time.Duration
	err     error
}
