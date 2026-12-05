//go:build linux

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/outbound"
)

func TestProbeUsesOnlyRequestedOutbound(t *testing.T) {
	var direct, proxied atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		direct.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer target.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != target.Listener.Addr().String() {
			t.Errorf("wrong proxy target %s %s", r.Method, r.Host)
			return
		}
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(4 * time.Second))
		io.WriteString(conn, "HTTP/1.1 200 Connection established\r\n\r\n")
		if _, err := http.ReadRequest(rw.Reader); err != nil {
			t.Error(err)
			return
		}
		proxied.Add(1)
		io.WriteString(conn, "HTTP/1.1 204 No Content\r\nConnection: close\r\n\r\n")
	}))
	defer proxy.Close()
	endpoint := fmt.Sprintf(`{"protocol":"http","tag":"chosen","settings":{"servers":[{"address":"127.0.0.1","port":%d}]}}`, proxy.Listener.Addr().(*net.TCPAddr).Port)
	server, err := core.StartInstance("json", []byte(`{"outbounds":[{"protocol":"freedom","tag":"default"},`+endpoint+`]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	socket := t.TempDir() + "/probe"
	listener, err := listenForProbes(server, socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	manager := server.GetFeature(outbound.ManagerType()).(outbound.Manager)
	chosen := manager.GetHandler("chosen")
	for _, tc := range []struct {
		name, tag, config string
		ready             bool
	}{
		{"active", "chosen", "", true},
		{"missing", "unknown", "", false},
		{"default route", "default", "", false},
		{"direct", "", `{"outbounds":[{"protocol":"freedom"}]}`, false},
		{"loopback", "", `{"outbounds":[{"protocol":"loopback"}]}`, false},
		{"ambiguous", "chosen", `{"outbounds":[]}`, false},
		{"multiple", "", `{"outbounds":[` + endpoint + `,{"protocol":"direct"}]}`, false},
		{"candidate", "", `{"outbounds":[` + endpoint + `]}`, true},
		{"invalid", "", `{"outbounds":[]}`, false},
		{"reused", "chosen", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := net.Dial("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			client.SetDeadline(time.Now().Add(5 * time.Second))
			header, err := json.Marshal(struct {
				Address, Tag string
				Config       json.RawMessage `json:",omitempty"`
			}{target.Listener.Addr().String(), tc.tag, json.RawMessage(tc.config)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.Write(header); err != nil {
				t.Fatal(err)
			}
			var ack [1]byte
			_, err = io.ReadFull(client, ack[:])
			if !tc.ready {
				if err != io.EOF {
					t.Fatalf("expected refusal, got %v, %v", ack, err)
				}
				return
			}
			if err != nil || ack[0] != 1 {
				t.Fatalf("ack: %v, %v", ack, err)
			}
			if _, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"); err != nil {
				t.Fatal(err)
			}
			res, err := http.ReadResponse(bufio.NewReader(client), nil)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != 204 {
				t.Fatal(res.Status)
			}
			if manager.GetHandler("chosen") != chosen || manager.GetDefaultHandler().Tag() != "default" || len(manager.ListHandlers(context.Background())) != 2 {
				t.Fatal("probe modified active handlers")
			}
		})
	}
	if proxied.Load() != 3 || direct.Load() != 0 {
		t.Fatalf("requests via chosen proxy: %d, directly: %d", proxied.Load(), direct.Load())
	}
}
