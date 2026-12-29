package serverObj

import (
	"encoding/json"
	"testing"

	"github.com/tidwall/gjson"
)

func TestHTTPTransportRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		protocol, transport, network, mode string
	}{
		{"trojan", "httpupgrade", "httpupgrade", ""},
		{"trojan", "xhttp", "xhttp", ""},
		{"trojan", "splithttp&mode=packet-up", "xhttp", "packet-up"},
		{"trojan-go", "xhttp&xhttpMode=stream-up", "xhttp", "stream-up"},
		{"vless", "httpupgrade", "httpupgrade", ""},
		{"vless", "splithttp&mode=stream-up", "xhttp", "stream-up"},
		{"vless", "websocket", "ws", ""},
	} {
		t.Run(tc.protocol+"/"+tc.transport, func(t *testing.T) {
			link := tc.protocol + "://demo@127.0.0.1:443?security=tls&host=web.example&path=%2Fx%3Fa%3Db&type=" + tc.transport
			for i := 0; i < 2; i++ {
				obj, err := NewFromLink(tc.protocol, link)
				if err != nil {
					t.Fatal(err)
				}
				cfg, err := obj.Configuration(PriorInfo{})
				if err != nil {
					t.Fatal(err)
				}
				raw, err := json.Marshal(cfg.CoreOutbound.StreamSettings)
				if err != nil {
					t.Fatal(err)
				}
				stream := gjson.ParseBytes(raw)
				settings := stream.Get(tc.network + "Settings")
				host := "host"
				if tc.network == "ws" {
					host = "headers.Host"
				}
				if stream.Get("security").String() != "tls" || stream.Get("network").String() != tc.network ||
					settings.Get(host).String() != "web.example" || settings.Get("path").String() != "/x?a=b" ||
					settings.Get("mode").String() != tc.mode {
					t.Fatalf("stream for %s = %s", link, raw)
				}
				link = obj.ExportToURL()
			}
		})
	}
}

func TestTrojanTransportDefaultsAndErrors(t *testing.T) {
	for _, link := range []string{
		"trojan://demo@127.0.0.1:443",
		"trojan://demo@127.0.0.1:443?type=tcp",
		"trojan://demo@127.0.0.1:443?type=raw",
		"trojan-go://demo@127.0.0.1:443?type=original",
	} {
		obj, err := ParseTrojanURL(link)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := obj.Configuration(PriorInfo{})
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.CoreOutbound.StreamSettings.Network; got != "" && got != "tcp" {
			t.Fatalf("%s: got network %q, want TCP", link, got)
		}
	}
	for _, transport := range []string{"unknown", "xhttp&extra=%7B%22noSSEHeader%22%3Atrue%7D"} {
		obj, err := ParseTrojanURL("trojan://demo@127.0.0.1:443?type=" + transport)
		if err == nil {
			_, err = obj.Configuration(PriorInfo{})
		}
		if err == nil {
			t.Errorf("type=%s: unsupported transport settings silently accepted", transport)
		}
	}
}
