package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"time"

	"github.com/xtls/xray-core/common/buf"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/outbound"
	"github.com/xtls/xray-core/transport"
)

// The parent creates a private directory for this instance. Never expose the
// probe channel on the LAN or the public gRPC interface.
func listenForProbes(server *core.Instance, path string) (net.Listener, error) {
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go serveProbe(server, conn)
		}
	}()
	return l, nil
}

func serveProbe(server *core.Instance, conn net.Conn) {
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	var req struct {
		Address string
		Tag     string
		Config  json.RawMessage
	}
	if err := json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&req); err != nil {
		return
	}
	if (req.Tag == "") == (len(req.Config) == 0) {
		return
	}
	dest, err := xnet.ParseDestination("tcp:" + req.Address)
	if err != nil || dest.Port == 0 {
		return
	}
	manager := server.GetFeature(outbound.ManagerType()).(outbound.Manager)
	var h outbound.Handler
	if req.Tag != "" {
		h = manager.GetHandler(req.Tag)
		if h == nil {
			return
		}
	} else {
		// A new subscription candidate may not be part of any active group.
		// Build just its handler, without installing a route or a stats counter.
		config, err := core.LoadConfig("json", bytes.NewReader(req.Config))
		if err != nil || len(config.Outbound) != 1 {
			return
		}
		config.Outbound[0].Tag = ""
		obj, err := core.CreateObject(server, config.Outbound[0])
		if err != nil {
			return
		}
		h = obj.(outbound.Handler)
		defer h.Close()
		if err := h.Start(); err != nil {
			return
		}
	}
	// Inspect the actual handler, not a user-controlled tag. Neither a
	// direct outbound nor a loopback into normal routing is a node check.
	switch h.ProxySettings().GetType() {
	case "xray.proxy.http.ClientConfig", "xray.proxy.socks.ClientConfig",
		"xray.proxy.vless.outbound.Config", "xray.proxy.vmess.outbound.Config",
		"xray.proxy.shadowsocks.ClientConfig", "xray.proxy.shadowsocks_2022.ClientConfig",
		"xray.proxy.trojan.ClientConfig", "xray.proxy.hysteria.ClientConfig",
		"xray.proxy.wireguard.DeviceConfig", "xray.proxy.masque.ClientConfig":
	default:
		return
	}
	// The client waits for this acknowledgement before sending HTTP or TLS.
	// A setup failure is local and must not count as a failed node.
	if _, err := conn.Write([]byte{1}); err != nil {
		return
	}
	ctx = session.ContextWithContent(ctx, &session.Content{SkipDNSResolve: true})
	ctx = session.ContextWithOutbounds(ctx, []*session.Outbound{{Tag: h.Tag(), Target: dest, OriginalTarget: dest}})
	h.Dispatch(ctx, &transport.Link{Reader: buf.NewReader(conn), Writer: buf.NewWriter(conn)})
}
