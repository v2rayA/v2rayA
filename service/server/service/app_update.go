package service

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/db/configure"
)

const updateDir = "/etc/v2raya-update/"
const updateTool = "/usr/libexec/v2raya-update"
const updateRun = "/var/run/v2raya-update/"

func OpenWrtUpdates() bool {
	if conf.OpenWrtUpdater != "enabled" {
		return false
	}
	info, err := os.Stat(updateTool)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

func updateValue(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

var guardDrop = regexp.MustCompile(`meta l4proto \{ (tcp, udp|udp, tcp|6, 17|17, 6) \} counter( packets [0-9]+ bytes [0-9]+)? drop\b`)

func updateGuardStatus() string {
	if !configure.GetSettingNotNil().ForwardKillSwitch {
		return "off"
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	rules, err := exec.CommandContext(ctx, "nft", "list", "chain", "inet", "v2raya_guard", "guard").Output()
	if err != nil || !strings.Contains(string(rules), "hook forward") || !guardDrop.Match(rules) {
		return "unknown"
	}
	return "on"
}

func AppUpdateStatus() map[string]any {
	return map[string]any{
		"guard":   updateGuardStatus(),
		"enabled": updateValue(updateDir+"enabled") == "1",
		"current": packageVersion(conf.Version),
		"remote":  updateValue(updateRun + "remote"),
		"checked": updateValue(updateRun + "checked"),
		"status":  updateValue(updateRun + "status"),
		"result":  updateValue(updateDir + "result"),
	}
}

func packageVersion(version string) string {
	if i := strings.Index(version, "-r"); i >= 0 {
		revision, _, _ := strings.Cut(version[i:], ".")
		return version[:i] + revision
	}
	return version
}

func SetAppUpdate(enabled bool) error {
	if err := os.MkdirAll(updateDir, 0700); err != nil {
		return err
	}
	value := "0"
	if enabled {
		value = "1"
	}
	return os.WriteFile(updateDir+"enabled", []byte(value), 0600)
}

func checkOpenWrt(installOnce bool) (bool, string, error) {
	if !OpenWrtUpdates() {
		return false, "", errors.New("missing OpenWrt update helper")
	}
	action := "check"
	if configure.GetSettingNotNil().ForwardKillSwitch {
		action = "check-guarded"
	}
	cmd := exec.Command(updateTool, action)
	if installOnce {
		cmd.Args = append(cmd.Args, "once")
	}
	err := cmd.Run()
	return updateValue(updateRun+"available") == "1", updateValue(updateRun + "remote"), err
}
