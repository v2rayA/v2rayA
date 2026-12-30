package serverObj

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestVlessXHTTPExtraRoundTrip(t *testing.T) {
	const extra = `{
		"sessionIDPlacement":"header","sessionIDKey":"X-Test",
		"seqPlacement":"query","seqKey":"step",
		"uplinkDataPlacement":"cookie","uplinkDataKey":"test","uplinkChunkSize":"128-256",
		"xmux":{"hKeepAlivePeriod":-1},"xPaddingBytes":"100-200"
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
		} {
			if !strings.Contains(string(b), want) {
				t.Errorf("missing %s in %s", want, b)
			}
		}
		link = obj.ExportToURL()
	}
}
