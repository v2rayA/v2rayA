package service

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-leo/slicex"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/v2ray"
)

func GetPorts() configure.Ports {
	p := configure.GetPortsNotNil()
	if p.HttpAuth.Accounts == nil {
		p.HttpAuth.Accounts = []configure.HttpAccount{}
	}
	return *p
}

// validateHttpAuth checks the account list the built-in HTTP inbounds would
// require. A half-filled entry would turn into a credential nobody can use,
// and HTTP Basic authentication splits at the first colon, so a username
// containing one can never match.
func validateHttpAuth(auth *configure.HttpAuth) error {
	if !auth.Enabled {
		return nil
	}
	if len(auth.Accounts) == 0 {
		return common.Coded("HTTP_AUTH_EMPTY", fmt.Errorf("HTTP proxy authentication is enabled but the username and password list is empty"), nil)
	}
	seen := make(map[string]struct{}, len(auth.Accounts))
	for i, account := range auth.Accounts {
		index := i + 1
		if account.Username == "" || account.Password == "" {
			return common.Coded("HTTP_AUTH_ACCOUNT_INVALID", fmt.Errorf("HTTP proxy authentication account %d needs both a username and a password", index), map[string]interface{}{"index": index})
		}
		if strings.Contains(account.Username, ":") {
			return common.Coded("HTTP_AUTH_USERNAME_INVALID", fmt.Errorf("HTTP proxy authentication username %q contains a colon", account.Username), map[string]interface{}{"username": account.Username})
		}
		if _, ok := seen[account.Username]; ok {
			return common.Coded("HTTP_AUTH_USERNAME_DUPLICATE", fmt.Errorf("HTTP proxy authentication username %q is listed more than once", account.Username), map[string]interface{}{"username": account.Username})
		}
		seen[account.Username] = struct{}{}
	}
	return nil
}

func SetPorts(ports *configure.Ports) (err error) {
	origin := GetPorts()
	previous := origin
	if err = validateHttpAuth(&ports.HttpAuth); err != nil {
		return err
	}
	set := map[int]struct{}{}
	for _, port := range []int{
		ports.Socks5,
		ports.Http,
		ports.Socks5WithPac,
		ports.HttpWithPac,
		ports.Vmess,
		ports.Api.Port,
	} {
		if port < 0 || port > 65535 {
			return common.Coded("INVALID_PORT", fmt.Errorf("port %d is outside valid range 0-65535", port), map[string]interface{}{"port": port})
		}
		if port == 0 {
			continue
		}
		if _, ok := set[port]; ok {
			return common.Coded("PORT_DUPLICATE", fmt.Errorf("port %d is assigned to more than one inbound; each port can be used once", port), map[string]interface{}{"port": port})
		}
		set[port] = struct{}{}
	}
	detectSyntax := make([]string, 0)
	if ports.Socks5 != origin.Socks5 {
		origin.Socks5 = ports.Socks5
		if origin.Socks5 != 0 {
			detectSyntax = append(detectSyntax, strconv.Itoa(origin.Socks5)+":tcp,udp")
		}
	}
	if ports.Http != origin.Http {
		origin.Http = ports.Http
		if origin.Http != 0 {
			detectSyntax = append(detectSyntax, strconv.Itoa(origin.Http)+":tcp")
		}
	}
	if ports.Socks5WithPac != origin.Socks5WithPac {
		origin.Socks5WithPac = ports.Socks5WithPac
		if origin.Socks5WithPac != 0 {
			detectSyntax = append(detectSyntax, strconv.Itoa(origin.Socks5WithPac)+":tcp,udp")
		}
	}
	if ports.HttpWithPac != origin.HttpWithPac {
		origin.HttpWithPac = ports.HttpWithPac
		if origin.HttpWithPac != 0 {
			detectSyntax = append(detectSyntax, strconv.Itoa(origin.HttpWithPac)+":tcp")
		}
	}
	if ports.Vmess != origin.Vmess {
		origin.Vmess = ports.Vmess
		if origin.Vmess != 0 {
			detectSyntax = append(detectSyntax, strconv.Itoa(origin.Vmess)+":tcp")
		}
	}
	if ports.Api.Port != origin.Api.Port || !reflect.DeepEqual(ports.Api.Services, origin.Api.Services) {
		origin.Api = ports.Api
		if origin.Api.Port != 0 {
			detectSyntax = append(detectSyntax, strconv.Itoa(origin.Api.Port)+":tcp")
		}
		// logger service is required
		origin.Api.Services = slicex.Uniq(append(origin.Api.Services, "LoggerService"))
	}
	if !reflect.DeepEqual(ports.HttpAuth, origin.HttpAuth) {
		origin.HttpAuth = configure.HttpAuth{
			Enabled:  ports.HttpAuth.Enabled,
			Accounts: append([]configure.HttpAccount{}, ports.HttpAuth.Accounts...),
		}
	}
	if err = v2ray.PortOccupied(detectSyntax); err != nil {
		return err
	}
	err = ApplyCoreConfig(func() func() error {
		return func() error { return configure.SetPorts(&previous) }
	}, func() error {
		return configure.SetPorts(&origin)
	})
	if err != nil {
		var failure *ApplyCoreConfigError
		if !errors.As(err, &failure) {
			return err
		}
		if failure.RestoreStoreErr != nil {
			return fmt.Errorf("%w; restoring previous ports failed: %v", failure.UpdateErr, failure.RestoreStoreErr)
		}
		if failure.RestoreUpdateErr != nil {
			return fmt.Errorf("%w; restarting with previous ports failed: %v", failure.UpdateErr, failure.RestoreUpdateErr)
		}
		return failure.UpdateErr
	}
	return nil
}
