package v2ray

import (
	"reflect"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

func inboundByTag(t *testing.T, tmpl *Template, tag string) *coreObj.Inbound {
	t.Helper()
	for i := range tmpl.Inbounds {
		if tmpl.Inbounds[i].Tag == tag {
			return &tmpl.Inbounds[i]
		}
	}
	t.Fatalf("no inbound with tag %q", tag)
	return nil
}

func TestHttpAuthAppliesOnlyToBuiltInHttpInbounds(t *testing.T) {
	cases := []struct {
		name string
		auth configure.HttpAuth
		want bool
	}{
		{
			name: "enabled",
			auth: configure.HttpAuth{
				Enabled: true,
				Accounts: []configure.HttpAccount{
					{Username: "alice", Password: "secret"},
					{Username: "bob", Password: "hunter2"},
				},
			},
			want: true,
		},
		{
			name: "disabled keeps the saved accounts out of the config",
			auth: configure.HttpAuth{
				Enabled:  false,
				Accounts: []configure.HttpAccount{{Username: "alice", Password: "secret"}},
			},
			want: false,
		},
		{
			name: "enabled without accounts leaves the ports open",
			auth: configure.HttpAuth{Enabled: true},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setting := configure.NewSetting()
			setting.Transparent = configure.TransparentClose
			previous := configure.GetPortsNotNil()
			previousCopy := *previous
			t.Cleanup(func() { _ = configure.SetPorts(&previousCopy) })

			if err := configure.SetPorts(&configure.Ports{
				Socks5:      20170,
				Http:        20171,
				HttpWithPac: 20172,
				HttpAuth:    tc.auth,
			}); err != nil {
				t.Fatal(err)
			}
			tmpl := baseTemplate(t, setting)
			if err := tmpl.setInbound(setting); err != nil {
				t.Fatal(err)
			}

			wantAccounts := []coreObj.Account{
				{User: "alice", Pass: "secret"},
				{User: "bob", Pass: "hunter2"},
			}
			for _, tag := range []string{"http", "rule-http"} {
				ib := inboundByTag(t, tmpl, tag)
				if !tc.want {
					if ib.Settings != nil && (ib.Settings.Auth == "password" || len(ib.Settings.Accounts) > 0) {
						t.Fatalf("%s inbound requires auth without it being enabled: %+v", tag, ib.Settings)
					}
					continue
				}
				if ib.Settings == nil || ib.Settings.Auth != "password" {
					t.Fatalf("%s inbound settings = %+v, want password auth", tag, ib.Settings)
				}
				if !reflect.DeepEqual(ib.Settings.Accounts, wantAccounts) {
					t.Fatalf("%s inbound accounts = %+v, want %+v", tag, ib.Settings.Accounts, wantAccounts)
				}
			}
			socks := inboundByTag(t, tmpl, "socks")
			if socks.Settings == nil || socks.Settings.Auth != "noauth" || len(socks.Settings.Accounts) != 0 {
				t.Fatalf("socks inbound settings changed: %+v", socks.Settings)
			}
		})
	}
}
