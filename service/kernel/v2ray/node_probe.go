package v2ray

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func (p *Process) removeProbeSocket() {
	if p.probeSocket != "" {
		_ = os.Remove(p.probeSocket)
		_ = os.Remove(filepath.Dir(p.probeSocket))
	}
}

// DialProbe binds one HTTP check to a specific node, even when the normal
// route would select another member of the same group.
func (p *Process) DialProbe(ctx context.Context, node serverObj.ServerObj, address string) (net.Conn, error) {
	req := struct {
		Address string
		Tag     string
		Config  *Template `json:",omitempty"`
	}{Address: address}
	// Names and addresses can survive a change of credentials.
	for tag, info := range p.template.serverInfoMap {
		if reflect.DeepEqual(info.Info, node) {
			req.Tag = tag
			break
		}
	}
	if req.Tag == "" {
		if node.NeedPluginPort() {
			return nil, fmt.Errorf("node probe requires a running plugin")
		}
		setting := *p.template.Setting
		setting.MuxOn = configure.No
		c, err := node.Configuration(serverObj.PriorInfo{
			Variant: p.template.Variant, CoreVersion: p.template.CoreVersion,
			Backend: resolveEffectiveBackend(node, &setting),
		})
		if err != nil {
			return nil, err
		}
		if len(c.ExtraOutbounds) > 0 || c.PluginChain != "" {
			return nil, fmt.Errorf("node probe requires a running plugin")
		}
		req.Config = &Template{Setting: &setting, Outbounds: []coreObj.OutboundObject{c.CoreOutbound}}
		req.Config.SetOutboundSockopt()
	}
	// No delimiter after the JSON object: the next byte belongs to HTTP or TLS.
	header, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", p.probeSocket)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	var ack [1]byte
	if _, err = conn.Write(header); err == nil {
		_, err = io.ReadFull(conn, ack[:])
	}
	if err != nil || ack[0] != 1 {
		conn.Close()
		return nil, fmt.Errorf("running core could not prepare node probe")
	}
	_ = conn.SetDeadline(time.Time{})
	return conn, nil
}
