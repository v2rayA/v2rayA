package serverObj

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestVlessKCPSettingsRoundTrip(t *testing.T) {
	const base = "vless://uuid@example.com:443?type="
	const fm = `{"udp":[{"type":"mkcp-legacy","settings":{"value":"secret"}},{"type":"mkcp-legacy","settings":{"header":"srtp"}}]}`
	for _, tc := range []struct {
		query, mask string
		mtu, tti    int
	}{
		{"kcp", "", 1350, 50},
		{"mkcp&mtu=1300", "", 1300, 50},
		{"kcp&tti=10", "", 1350, 10},
		{"kcp&headerType=srtp&seed=secret", fm, 1350, 50},
		{"kcp&headerType=wechat-video", `{"udp":[{"type":"mkcp-legacy","settings":{"value":""}},{"type":"mkcp-legacy","settings":{"header":"wechat"}}]}`, 1350, 50},
		{"kcp&mtu=1200&tti=20&fm=" + url.QueryEscape(fm), fm, 1200, 20},
	} {
		t.Run(tc.query, func(t *testing.T) {
			node, err := ParseVlessURL(base + tc.query)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(node)
			if err != nil {
				t.Fatal(err)
			}
			var stored V2Ray
			if err := json.Unmarshal(raw, &stored); err != nil {
				t.Fatal(err)
			}
			clone, err := ParseVlessURL(stored.ExportToURL())
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range []*V2Ray{node, &stored, clone} {
				cfg, err := n.Configuration(PriorInfo{})
				if err != nil {
					t.Fatal(err)
				}
				stream := cfg.CoreOutbound.StreamSettings
				if k := stream.KcpSettings; k.Mtu != tc.mtu || k.Tti != tc.tti {
					t.Errorf("mtu=%d, tti=%d, want %d, %d", k.Mtu, k.Tti, tc.mtu, tc.tti)
				}
				if tc.mask == "" && stream.FinalMask == nil {
					continue
				}
				mask, err := json.Marshal(stream.FinalMask)
				if err != nil || string(mask) != tc.mask {
					t.Errorf("finalmask = %s, want %s, err=%v", mask, tc.mask, err)
				}
			}
		})
	}
}

func TestVlessKCPRejectsInvalidSettings(t *testing.T) {
	const link = "vless://uuid@example.com:443?type=kcp&"
	for _, query := range []string{"mtu=20", "tti=9", "tti=1001", "fm=null", "fm=%7B",
		"fm=" + url.QueryEscape(`{"udp":[{"type":"mkcp-legacy","settings":42}]}`)} {
		if _, err := ParseVlessURL(link + query); err == nil {
			t.Errorf("accepted %s", query)
		}
	}
	for _, layer := range []string{"noise", "xdns", "unknown"} {
		mask := `{"udp":[{"type":"mkcp-legacy"},{"type":"` + layer + `"}]}`
		if _, err := ParseVlessURL(link + "fm=" + url.QueryEscape(mask)); err == nil || !strings.Contains(err.Error(), layer) {
			t.Errorf("expected an error naming %s, got %v", layer, err)
		}
	}
}
