package service

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func TestVlessSystemCA(t *testing.T) {
	const link = "vless://uuid@host:443?security=tls&type=ws&sni=front.example&verifyPeerCertByName=peer.example"
	for _, tc := range []struct{ query, want string }{
		{"", ""},
		{"&useSystemCA=false", ""},
		{"&allowInsecure=true", ""},
		{"&useSystemCA=true", "true"},
		{"&unrelated=%zz&useSystemCA=%74rue", "true"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			node, err := ResolveURL(link + tc.query)
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(configure.ServerRaw{ServerObj: node})
			if err != nil {
				t.Fatal(err)
			}
			stored, err := configure.Bytes2ServerRaw(b)
			if err != nil {
				t.Fatal(err)
			}
			if link := stored.ServerObj.ExportToURL(); strings.Contains(link, "useSystemCA=") != (tc.want != "") {
				t.Errorf("unexpected export: %s", link)
			}
			clone := cloneProbeNodes([]serverObj.ServerObj{stored.ServerObj})[0]
			if clone == nil {
				t.Fatal("failed to clone probe node")
			}
			for _, obj := range []serverObj.ServerObj{stored.ServerObj, clone} {
				cfg, err := obj.Configuration(serverObj.PriorInfo{})
				if err != nil {
					t.Fatal(err)
				}
				raw, err := json.Marshal(cfg.CoreOutbound.StreamSettings)
				if err != nil {
					t.Fatal(err)
				}
				stream := gjson.ParseBytes(raw)
				tls := stream.Get("tlsSettings")
				if stream.Get("security").Str != "tls" || tls.Get("useSystemCA").Raw != tc.want ||
					tls.Get("serverName").Str != "front.example" || tls.Get("verifyPeerCertByName").Str != "peer.example" ||
					tls.Get("allowInsecure").Exists() {
					t.Errorf("unexpected stream settings: %s", raw)
				}
			}
		})
	}
}

func TestVmessSystemCA(t *testing.T) {
	for _, tc := range []struct{ field, want string }{
		{"", ""},
		{`,"useSystemCA":false`, ""},
		{`,"useSystemCA":true`, "true"},
	} {
		payload := `{"add":"host","port":443,"net":"ws","tls":"tls"` + tc.field + "}"
		node, err := ResolveURL("vmess://" + base64.StdEncoding.EncodeToString([]byte(payload)))
		if err != nil {
			t.Fatal(err)
		}
		clone := cloneProbeNodes([]serverObj.ServerObj{node})[0]
		raw, err := json.Marshal(clone)
		if err != nil || clone == nil || gjson.GetBytes(raw, "useSystemCA").Raw != tc.want {
			t.Errorf("%s: unexpected probe node %s, %v", payload, raw, err)
		}
	}
}

func TestInvalidSystemCA(t *testing.T) {
	for _, query := range []string{
		"security=tls&useSystemCA=1", "security=tls&useSystemCA=", "security=tls&useSystemCA=%zz",
		"security=tls&useSystemCA=true&useSystemCA=false", "security=tls&useSystemCA=%zz&useSystemCA=true",
		"useSystemCA=true", "security=none&useSystemCA=true", "security=reality&useSystemCA=true",
		"security=tls&security=none&useSystemCA=true",
	} {
		if _, err := ResolveURL("vless://uuid@host:443?" + query); err == nil {
			t.Errorf("accepted %s", query)
		}
	}
	for _, fields := range []string{
		`"useSystemCA":"true"`, `"useSystemCA":1`, `"useSystemCA":null`,
		`"useSystemCA":false,"useSystemCA":true`, `"useSystemCA":false,"UseSystemCA":true`,
		`"tls":"none","useSystemCA":true`,
	} {
		payload := `{"add":"host","port":443,"tls":"tls",` + fields + "}"
		if _, err := ResolveURL("vmess://" + base64.StdEncoding.EncodeToString([]byte(payload))); err == nil {
			t.Errorf("accepted %s", fields)
		}
	}
}
