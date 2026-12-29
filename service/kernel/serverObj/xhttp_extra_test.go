package serverObj

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestVlessXHTTPExtraRoundTrip(t *testing.T) {
	const extra = `{
		"sessionIDPlacement":"header","sessionIDKey":"X-Test",
		"seqPlacement":"query","seqKey":"step",
		"uplinkDataPlacement":"cookie","uplinkDataKey":"test","uplinkChunkSize":"128-256",
		"xmux":{"hKeepAlivePeriod":-1},"xPaddingBytes":"100-200",
		"downloadSettings":{"network":"xhttp","xhttpSettings":{"path":"/d"}}
	}`
	link := "vless://uuid@example.com:443?security=tls&sni=cert.example&type=xhttp&mode=packet-up&path=%2Fx&extra=" + url.QueryEscape(extra)
	for range 2 {
		obj, err := NewFromLink("vless", link)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := obj.Configuration(PriorInfo{})
		if err != nil {
			t.Fatal(err)
		}
		xs := cfg.CoreOutbound.StreamSettings.XHTTPSettings
		b, err := json.Marshal(xs)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`"path":"/x"`, `"mode":"packet-up"`, `"xPaddingBytes":"100-200"`, `"hKeepAlivePeriod":-1`,
			`"sessionIDPlacement":"header"`, `"sessionIDKey":"X-Test"`, `"seqPlacement":"query"`, `"seqKey":"step"`,
			`"uplinkDataPlacement":"cookie"`, `"uplinkDataKey":"test"`, `"uplinkChunkSize":"128-256"`,
			`"downloadSettings":{`, `"path":"/d"`, `"address":"example.com"`, `"port":443`,
			`"security":"tls"`, `"serverName":"cert.example"`,
		} {
			if !strings.Contains(string(b), want) {
				t.Errorf("missing %s in %s", want, b)
			}
		}
		link = obj.ExportToURL()
		if strings.Contains(link, "address") {
			t.Fatal("Configuration modified the saved download destination")
		}
	}
}

func TestVlessXHTTPDownloadSettings(t *testing.T) {
	const base = "vless://uuid@example.com:443?security=tls&type=xhttp&mode=stream-up&extra="
	const extra = `{"downloadSettings":{"network":"xhttp","address":"download.example","port":8443,"security":"tls","tlsSettings":{"serverName":"download.example"}}}`
	obj, err := NewFromLink("vless", base+url.QueryEscape(extra))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := obj.Configuration(PriorInfo{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(cfg.CoreOutbound.StreamSettings.XHTTPSettings)
	if err != nil {
		t.Fatal(err)
	}
	d := gjson.GetBytes(raw, "downloadSettings")
	if d.Get("address").String() != "download.example" || d.Get("port").Int() != 8443 || d.Get("tlsSettings.serverName").String() != "download.example" {
		t.Errorf("incorrect download destination: %s", d)
	}
	for _, invalid := range []string{
		`{"network":"tcp"}`,
		`{"security":"tls","tlsSettings":{"certificates":[{"certificateFile":"example.pem"}]}}`,
		`{"network":"xhttp","xhttpSettings":{"downloadSettings":{}}}`,
	} {
		obj, err := NewFromLink("vless", base+url.QueryEscape(`{"downloadSettings":`+invalid+`}`))
		if err == nil {
			_, err = obj.Configuration(PriorInfo{})
		}
		if err == nil {
			t.Errorf("accepted download settings %s", invalid)
		}
	}
}
