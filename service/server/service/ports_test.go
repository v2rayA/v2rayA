package service

import (
	"errors"
	"reflect"
	"testing"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
)

func storedPorts(t *testing.T, ports configure.Ports) {
	t.Helper()
	previous := configure.GetPortsNotNil()
	previousCopy := *previous
	t.Cleanup(func() { _ = configure.SetPorts(&previousCopy) })
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
}

func TestSetPortsRejectsInvalidHttpAuth(t *testing.T) {
	storedPorts(t, configure.Ports{Socks5: 20170, Http: 20171, HttpWithPac: 20172})
	cases := []struct {
		name string
		auth configure.HttpAuth
		code string
	}{
		{
			name: "enabled without accounts",
			auth: configure.HttpAuth{Enabled: true},
			code: "HTTP_AUTH_EMPTY",
		},
		{
			name: "missing password",
			auth: configure.HttpAuth{Enabled: true, Accounts: []configure.HttpAccount{{Username: "alice"}}},
			code: "HTTP_AUTH_ACCOUNT_INVALID",
		},
		{
			name: "missing username",
			auth: configure.HttpAuth{Enabled: true, Accounts: []configure.HttpAccount{{Password: "secret"}}},
			code: "HTTP_AUTH_ACCOUNT_INVALID",
		},
		{
			name: "colon in username",
			auth: configure.HttpAuth{Enabled: true, Accounts: []configure.HttpAccount{{Username: "al:ice", Password: "secret"}}},
			code: "HTTP_AUTH_USERNAME_INVALID",
		},
		{
			name: "duplicate username",
			auth: configure.HttpAuth{Enabled: true, Accounts: []configure.HttpAccount{
				{Username: "alice", Password: "secret"},
				{Username: "alice", Password: "other"},
			}},
			code: "HTTP_AUTH_USERNAME_DUPLICATE",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := SetPorts(&configure.Ports{Socks5: 20170, Http: 20171, HttpWithPac: 20172, HttpAuth: tc.auth})
			var coded *common.CodedError
			if !errors.As(err, &coded) || coded.Code != tc.code {
				t.Fatalf("error = %v, want %s", err, tc.code)
			}
			if got := configure.GetPortsNotNil().HttpAuth; !reflect.DeepEqual(got, configure.HttpAuth{}) {
				t.Fatalf("rejected auth was stored: %+v", got)
			}
		})
	}
}

func TestSetPortsStoresHttpAuth(t *testing.T) {
	storedPorts(t, configure.Ports{Socks5: 20170, Http: 20171, HttpWithPac: 20172})
	auth := configure.HttpAuth{
		Enabled: true,
		Accounts: []configure.HttpAccount{
			{Username: "alice", Password: "secret"},
			{Username: "bob", Password: "hunter2"},
		},
	}
	if err := SetPorts(&configure.Ports{Socks5: 20170, Http: 20171, HttpWithPac: 20172, HttpAuth: auth}); err != nil {
		t.Fatal(err)
	}
	if got := GetPorts().HttpAuth; !reflect.DeepEqual(got, auth) {
		t.Fatalf("GetPorts httpAuth = %+v, want %+v", got, auth)
	}
	if got := configure.GetPortsNotNil().HttpAuth; !reflect.DeepEqual(got, auth) {
		t.Fatalf("stored httpAuth = %+v, want %+v", got, auth)
	}
}

func TestGetPortsReturnsAnEmptyHttpAuthList(t *testing.T) {
	storedPorts(t, configure.Ports{Socks5: 20170, Http: 20171, HttpWithPac: 20172})
	if accounts := GetPorts().HttpAuth.Accounts; accounts == nil || len(accounts) != 0 {
		t.Fatalf("accounts = %#v, want an empty list", accounts)
	}
}
