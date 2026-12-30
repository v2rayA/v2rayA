package serverObj

import (
	"strings"
	"testing"
)

func TestHysteria2TLSSettings(t *testing.T) {
	pin := strings.Repeat("ab", 32)
	for _, tc := range []struct{ query, ech, name string }{
		{"ech=AAH%2B%2Fw%3D%3D&pinSHA256=" + pin, "AAH+/w==", ""},
		{"ech=AAH+/w==&pinSha256=" + pin, "AAH+/w==", ""},
		{"pinnedPeerCertSha256=" + pin + "&verifyPeerCertByName=test.example", "", "test.example"},
		{"pinned_peer_cert_sha256=" + pin + "&verify_peer_cert_by_name=test.example", "", "test.example"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			link := "hy2://demo@host:443/?sni=front.example&" + tc.query
			server, err := ParseHysteria2URL(link)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := server.Configuration(PriorInfo{})
			if err != nil {
				t.Fatal(err)
			}
			tls := cfg.CoreOutbound.StreamSettings.TLSSettings
			if tls == nil || tls.ServerName != "front.example" || tls.ECHConfigList != tc.ech ||
				tls.PinnedPeerCertSha256 != pin || tls.VerifyPeerCertByName != tc.name {
				t.Errorf("TLS settings = %+v", tls)
			}
			if server.ExportToURL() != link {
				t.Error("configuration changed the stored URI")
			}
		})
	}
}
