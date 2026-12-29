package serverObj

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestWireGuardAddresses(t *testing.T) {
	const link = "wireguard://private@host:51820?publicKey=public"
	for _, tc := range []struct{ query, want string }{
		{"", ""},
		{"&address=", ""},
		{"&address=10.0.0.2/32", `["10.0.0.2/32"]`},
		{"&address=10.0.0.2/32%2C%20fd00::2/128", `["10.0.0.2/32","fd00::2/128"]`},
		{"&address=10.0.0.2&address=fd00::2", `["10.0.0.2","fd00::2"]`},
	} {
		t.Run(tc.query, func(t *testing.T) {
			server, err := ParseWireGuardURL(link + tc.query)
			if err != nil {
				t.Fatal(err)
			}
			again, err := ParseWireGuardURL(server.ExportToURL())
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range []*WireGuard{server, again} {
				cfg, err := s.Configuration(PriorInfo{})
				if err != nil {
					t.Fatal(err)
				}
				var settings map[string]json.RawMessage
				if err := json.Unmarshal(cfg.CoreOutbound.Settings.Inlined, &settings); err != nil {
					t.Fatal(err)
				}
				if got := string(settings["address"]); got != tc.want {
					t.Errorf("address = %q, want %q", got, tc.want)
				}
			}
		})
	}
}

func TestWireGuardRejectsInvalidAddresses(t *testing.T) {
	for _, address := range []string{"10.0.0.2/33", "10.0.0.2/32,", "bad,fd00::2", "%zz"} {
		if _, err := ParseWireGuardURL("wireguard://private@host:51820?address=" + address); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("import %q: %v", address, err)
		}
		stored := WireGuard{Address: address}
		if _, err := stored.Configuration(PriorInfo{}); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("stored %q: %v", address, err)
		}
	}
}
