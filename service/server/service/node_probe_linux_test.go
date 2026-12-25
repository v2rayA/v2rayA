package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
	"github.com/v2rayA/v2rayA/kernel/v2ray"
	"golang.org/x/sys/unix"
)

func TestNodeProbeRunningCore(t *testing.T) {
	testNodeProbeRealCore(t, true)
}

func TestProbeCoreMemory(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOST_PROC", dir)
	for _, tc := range []struct {
		availableKiB int
		wantStart    bool
	}{
		{21532, false},
		{40*1024 - 1, false},
		{40 * 1024, true},
	} {
		data := fmt.Sprintf("MemTotal: 239564 kB\nMemAvailable: %d kB\n", tc.availableKiB)
		if err := os.WriteFile(filepath.Join(dir, "meminfo"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		err := checkProbeMemory()
		if (err == nil) != tc.wantStart || (err != nil && !strings.Contains(err.Error(), "40 MiB")) {
			t.Errorf("%d KiB available: %v", tc.availableKiB, err)
		}
	}
}

type observedProbeNode struct {
	serverObj.SOCKS
	prepared bool
}

func (n *observedProbeNode) NeedPluginPort() bool {
	n.prepared = true
	return false
}

func TestLowMemoryProbeSetup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOST_PROC", dir)
	if err := checkProbeMemory(); err == nil {
		t.Fatal("missing meminfo must defer the probe")
	}
	if err := os.WriteFile(filepath.Join(dir, "meminfo"), []byte("MemTotal: 239564 kB\nMemAvailable: 21532 kB\n"), 0600); err != nil {
		t.Fatal(err)
	}
	env := conf.GetEnvironmentConfig()
	before := env.V2rayBin
	t.Cleanup(func() { env.V2rayBin = before })
	env.V2rayBin = filepath.Join(dir, "missing-core")
	node := &observedProbeNode{SOCKS: serverObj.SOCKS{Server: "127.0.0.1", Port: 1080, Protocol: "socks5"}}
	ok, err := anyReachable(context.Background(), []serverObj.ServerObj{node}, "http://localhost/", time.Second)
	if ok || err == nil {
		t.Fatalf("local failure reported as a probe result: %v, %v", ok, err)
	}
	if common.IsOpenWrt() {
		if node.prepared || !strings.Contains(err.Error(), "40 MiB") {
			t.Fatalf("low memory should defer before preparing a node: prepared=%v, err=%v", node.prepared, err)
		}
	} else if !node.prepared {
		t.Fatal("the OpenWrt threshold must not apply on other Linux hosts")
	}
}

func TestProbeCoreDiesWithParent(t *testing.T) {
	if bin := os.Getenv("V2RAYA_TEST_PROBE_PARENT"); bin != "" {
		conf.GetEnvironmentConfig().V2rayBin = bin
		stop, err := startProbeCore(context.Background(), &v2ray.Template{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		time.Sleep(30 * time.Second)
		return
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "probe")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho $$ > \"$TMPDIR/ready\"\nexec sleep 30\n"), 0700); err != nil {
		t.Fatal(err)
	}
	parent := exec.Command(os.Args[0], "-test.run=^TestProbeCoreDiesWithParent$")
	parent.Env = append(os.Environ(), "TMPDIR="+dir, "V2RAYA_TEST_PROBE_PARENT="+bin)
	parent.Stdout, parent.Stderr = os.Stdout, os.Stderr
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = parent.Process.Kill(); _ = parent.Wait() }()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		data, _ := os.ReadFile(filepath.Join(dir, "ready"))
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			continue
		}
		fd, err := unix.PidfdOpen(pid, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer unix.Close(fd)
		defer unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
		if err := parent.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
			n, err := unix.Poll(poll, 100)
			if err == unix.EINTR {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			if n == 1 && poll[0].Revents&unix.POLLIN != 0 {
				return
			}
		}
		t.Fatal("probe survived its parent")
	}
	t.Fatal("probe did not start")
}
