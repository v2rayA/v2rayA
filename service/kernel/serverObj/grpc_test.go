package serverObj

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestVlessGRPCSettingsRoundTrip(t *testing.T) {
	const link = "vless://uuid@example.com:443?type=grpc&security=tls"
	for _, tc := range []struct {
		query, service, authority string
		multi                     bool
	}{
		{"", "", "", false},
		{"&serviceName=GunService&mode=gun", "GunService", "", false},
		{"&serviceName=foo%2Fbar&mode=multi&authority=route.example%3A443", "foo/bar", "route.example:443", true},
		{"&multiMode=true", "", "", true},
		{"&multiMode=false&mode=multi", "", "", false},
	} {
		t.Run(tc.query, func(t *testing.T) {
			node, err := ParseVlessURL(link + tc.query)
			if err != nil {
				t.Fatal(err)
			}
			check := func(node *V2Ray) {
				t.Helper()
				cfg, err := node.Configuration(PriorInfo{})
				if err != nil {
					t.Fatal(err)
				}
				raw, err := json.Marshal(cfg.CoreOutbound.StreamSettings.GrpcSettings)
				if err != nil {
					t.Fatal(err)
				}
				grpc := gjson.ParseBytes(raw)
				if grpc.Get("serviceName").String() != tc.service || grpc.Get("authority").String() != tc.authority || grpc.Get("multiMode").Bool() != tc.multi {
					t.Fatalf("unexpected grpcSettings: %s", raw)
				}
			}
			check(node)
			exported := node.ExportToURL()
			if tc.multi && !strings.Contains(exported, "mode=multi") {
				t.Errorf("missing mode=multi in %s", exported)
			}
			clone, err := ParseVlessURL(exported)
			if err != nil {
				t.Fatal(err)
			}
			check(clone)
		})
	}
}
