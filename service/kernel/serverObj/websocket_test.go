package serverObj

import (
	"net/url"
	"testing"
)

func TestWebSocketEarlyData(t *testing.T) {
	const base = "vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?security=tls&type=ws&path="
	for _, tt := range []struct{ path, params, want string }{
		{"/x", "&maxEarlyData=2048&earlyDataHeaderName=Sec-WebSocket-Protocol", "/x?ed=2048"},
		{"/x?ed=2048", "", "/x?ed=2048"},
		{"/x?ed=512", "&maxEarlyData=2048", "/x?ed=512"},
		{"/a%2Fb?x=a%2Bb&x=c", "&maxEarlyData=128", "/a%2Fb?ed=128&x=a%2Bb&x=c"},
		{"/x", "&maxEarlyData=0", "/x"},
	} {
		link := base + url.QueryEscape(tt.path) + tt.params
		for range 2 {
			obj, err := NewFromLink("vless", link)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := obj.Configuration(PriorInfo{})
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.CoreOutbound.StreamSettings.WsSettings.Path; got != tt.want {
				t.Errorf("WebSocket path = %q, want %q", got, tt.want)
			}
			if obj.(*V2Ray).Path != tt.path {
				t.Fatal("Configuration modified the saved path")
			}
			link = obj.ExportToURL()
		}
	}
}

func TestWebSocketInvalidEarlyData(t *testing.T) {
	for _, params := range []string{
		"maxEarlyData=2048&earlyDataHeaderName=X-Custom",
		"maxEarlyData=-1", "maxEarlyData=4294967296",
	} {
		obj, err := NewFromLink("vless", "vless://uuid@example.com:443?type=ws&"+params)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := obj.Configuration(PriorInfo{}); err == nil {
			t.Errorf("accepted %s", params)
		}
	}
}

func TestSip003WebSocketQuery(t *testing.T) {
	for _, path := range []string{`/ws?ed\=2048&x\=a\=b`, "/ws?ed=2048&x=a=b"} {
		link := "ss://aes-128-gcm:demo@example.com:8388/?plugin=" + url.QueryEscape("v2ray-plugin;path="+path+";tls")
		for range 2 {
			obj, err := NewFromLink("ss", link)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := obj.Configuration(PriorInfo{})
			if err != nil {
				t.Fatal(err)
			}
			stream := cfg.CoreOutbound.StreamSettings
			if stream.WsSettings.Path != "/ws?ed=2048&x=a=b" || stream.Security != "tls" {
				t.Errorf("plugin path %q, security %q", stream.WsSettings.Path, stream.Security)
			}
			link = obj.ExportToURL()
		}
	}
}
