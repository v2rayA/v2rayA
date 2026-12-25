package service

import (
	"testing"

	"github.com/v2rayA/v2rayA/conf"
)

func TestGuardDrop(t *testing.T) {
	for rule, want := range map[string]bool{
		"meta l4proto { tcp, udp } counter packets 15 bytes 4096 drop": true,
		"meta l4proto { 6, 17 } counter drop":                          true,
		"meta l4proto tcp counter packets 1 bytes 40 drop":             false,
		"meta l4proto { tcp, udp } counter packets 0 bytes 0 accept":   false,
		"": false,
	} {
		if guardDrop.MatchString(rule) != want {
			t.Errorf("unexpected match for %q", rule)
		}
	}
}

func TestOpenWrtPackageVersion(t *testing.T) {
	for version, want := range map[string]string{
		"2026.11.28-r1.4a97ce6b02e0": "2026.11.28-r1",
		"2026.12.04-r12":             "2026.12.04-r12",
		"debug":                      "debug",
	} {
		if got := packageVersion(version); got != want {
			t.Errorf("packageVersion(%q) = %q, want %q", version, got, want)
		}
	}
}

func TestOpenWrtNeverFallsBackToUpstream(t *testing.T) {
	old := conf.OpenWrtUpdater
	defer func() { conf.OpenWrtUpdater = old }()
	conf.OpenWrtUpdater = "enabled"
	if OpenWrtUpdates() {
		t.Skip("a real OpenWrt helper is installed")
	}
	if found, remote, err := CheckUpdate(); err == nil || found || remote != "" {
		t.Fatal("missing updater must fail closed")
	}
}

func TestCheckUpdateBusy(t *testing.T) {
	checking.Store(true)
	defer checking.Store(false)
	if _, _, err := CheckUpdate(); err == nil {
		t.Fatal("concurrent check accepted")
	}
}
