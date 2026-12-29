package serverObj

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestVlessTLSAliases(t *testing.T) {
	const link = "vless://uuid@host:443?security=tls&type=ws&sni=front.example&"
	const pin64 = "YAeLpzeMUkvQyVF5zpGov2ZMfdNfnfqkFHEf+w4EA+c="
	const pin = "60078ba7378c524bd0c95179ce91a8bf664c7dd35f9dfaa414711ffb0e0403e7"
	for _, query := range []string{
		"pcs=" + pin + "&vcn=test.example",
		"pinnedPeerCertSha256=" + pin + "&verifyPeerCertByName=test.example",
		"pcs=" + pin64 + "&pinnedPeerCertSha256=" + strings.ToUpper(pin) + "&vcn=test.example",
		"optional=%zz&other=foo;bar&pcs=" + pin64 + "&vcn=test.example",
	} {
		server, err := ParseVlessURL(link + query)
		if err != nil {
			t.Fatal(err)
		}
		again, err := ParseVlessURL(server.ExportToURL())
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range []*V2Ray{server, again} {
			cfg, err := node.Configuration(PriorInfo{})
			if err != nil {
				t.Fatal(err)
			}
			tls := cfg.CoreOutbound.StreamSettings.TLSSettings
			if tls == nil || tls.ServerName != "front.example" || tls.PinnedPeerCertSha256 != pin || tls.VerifyPeerCertByName != "test.example" {
				t.Errorf("TLS settings = %+v", tls)
			}
		}
	}
}

func TestVmessTLSAliases(t *testing.T) {
	pin := strings.Repeat("ab", 32)
	payload := `{"add":"host","port":443,"tls":"tls","fp":"firefox","pcs":"` + pin + `","vcn":"a.example,b.example"}`
	server, err := ParseVmessURL("vmess://" + base64.StdEncoding.EncodeToString([]byte(payload)))
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseVmessURL(server.ExportToURL())
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range []*V2Ray{server, again} {
		if node.Fingerprint != "firefox" || node.PinnedPeerCertSha256 != pin || node.VerifyPeerCertByName != "a.example,b.example" {
			t.Error("VMess TLS fields lost during import or export")
		}
	}
}

func TestInvalidTLSAliases(t *testing.T) {
	for _, query := range []string{
		"pcs=%zz", "pcs=bad", "pcs=%2C", "vcn=invalid%20name", "vcn=invalid+name",
		"pinnedPeerCertSha256=%zz", "verifyPeerCertByName=%zz", "vcn=a.example;b.example",
		"pcs=" + strings.Repeat("01", 32) + "&pinnedPeerCertSha256=" + strings.Repeat("ab", 32),
		"vcn=a.example&verifyPeerCertByName=b.example", "vcn=a.example&vcn=b.example",
	} {
		if _, err := ParseVlessURL("vless://uuid@host:443?security=tls&" + query); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("%s: %v", query, err)
		}
	}
	for _, fields := range []string{`"pcs":false`, `"pcs":"bad"`, `"fp":"firefox","fingerprint":"chrome"`, `"vcn":"x","verifyPeerCertByName":"y"`} {
		payload := `{"add":"host","port":"443","tls":"tls",` + fields + "}"
		if _, err := ParseVmessURL("vmess://" + base64.StdEncoding.EncodeToString([]byte(payload))); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("%s: %v", fields, err)
		}
	}
}
