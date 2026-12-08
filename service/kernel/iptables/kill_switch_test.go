package iptables

import (
	"strings"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
)

func TestForwardKillSwitch(t *testing.T) {
	old, run := Redirect, executeCommandWithInput
	t.Cleanup(func() { Redirect, executeCommandWithInput = old, run })
	Redirect = &nftRedirect{}
	var batches []string
	executeCommandWithInput = func(cmd string, args []string, rules string) error {
		if cmd != "nft" || strings.Join(args, " ") != "-f -" {
			t.Fatal(cmd, args)
		}
		batches = append(batches, rules)
		return nil
	}
	g := configure.TproxyWhiteIpGroups{CustomIps: []string{" 192.0.2.0/24 ", "2001:db8::/32"}}
	if err := SetForwardKillSwitch(true, g); err != nil {
		t.Fatal(err)
	}
	if len(batches) != 1 {
		t.Fatal(batches)
	}
	for _, want := range []string{
		"hook forward", "ct direction reply return", "192.0.2.0/24", "2001:db8::/32",
		"ip daddr @direct4 return", "ip6 daddr @direct6 return", "meta l4proto { tcp, udp } counter drop",
	} {
		if !strings.Contains(batches[0], want) {
			t.Fatalf("missing %q in %s", want, batches[0])
		}
	}
	Redirect = &legacyRedirect{}
	if err := SetForwardKillSwitch(true, g); err == nil || len(batches) != 1 {
		t.Fatal("legacy backend accepted the switch")
	}
	Redirect = &nftRedirect{}
	g.CustomIps = []string{"1.2.3.4; flush ruleset"}
	if err := SetForwardKillSwitch(true, g); err == nil || len(batches) != 1 {
		t.Fatal("invalid CIDR reached nft")
	}
	if err := SetForwardKillSwitch(false, g); err != nil || len(batches) != 2 || strings.Contains(batches[1], "hook") {
		t.Fatal(err, batches)
	}
	if rules := forwardRules(true, nil, nil); strings.Contains(rules, "daddr") || !strings.Contains(rules, "counter drop") {
		t.Fatal(rules)
	}
}
