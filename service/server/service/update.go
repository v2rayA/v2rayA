package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/conf"
)

var checking atomic.Bool
var release struct {
	sync.RWMutex
	found  bool
	remote string
}

func UpdateVersion() (bool, string) {
	release.RLock()
	defer release.RUnlock()
	return release.found, release.remote
}

func CheckUpdate() (bool, string, error) {
	return CheckAppUpdate(false)
}

func CheckAppUpdate(installOnce bool) (found bool, remote string, err error) {
	if !checking.CompareAndSwap(false, true) {
		return false, "", errors.New("update check in progress")
	}
	defer checking.Store(false)
	if conf.OpenWrtUpdater == "enabled" {
		found, remote, err = checkOpenWrt(installOnce)
	} else {
		found, remote, err = checkUpstream()
	}
	if err == nil {
		release.Lock()
		release.found, release.remote = found, remote
		release.Unlock()
	}
	return
}

func checkUpstream() (foundNew bool, remoteVersion string, err error) {
	arch := runtime.GOARCH
	switch arch {
	case "386":
		arch = "i386"
	case "arm":
		arch = "armhf"
	case "mipsle":
		arch = "mips32le"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://raw.githubusercontent.com/v2rayA/v2raya-apt/master/dists/v2raya/main/binary-" + arch + "/Packages", nil)
	if err != nil {
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(resp.Body)
	if err != nil {
		return
	}
	s := buf.String()
	l := strings.Index(s, "Package: v2raya")
	if l < 0 {
		return false, "", fmt.Errorf("the APT package index has no v2rayA entry; cannot tell whether a newer version exists")
	}
	s = s[l:]
	prefix := "Version: "
	l = strings.Index(s, prefix)
	if l < 0 {
		return false, "", fmt.Errorf("the v2rayA entry in the APT package index has no Version field")
	}
	s = s[l+len(prefix):]
	r := strings.Index(s, "\n")
	if r < 0 { // Go to end if no newline
		r = len(s)
	}
	s = s[:r]
	// Remote version obtained
	ge, err := common.VersionGreaterEqual(conf.Version, s)
	return !ge, s, err
}
