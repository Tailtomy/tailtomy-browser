package main

import (
	"net/netip"
	"strings"
	"testing"
)

func TestWSLNetwork(t *testing.T) {
	rules := networkRules([]netip.Prefix{netip.MustParsePrefix("8.8.8.9/24")}, true)
	for _, s := range []string{"-P OUTPUT DROP", "-P INPUT DROP", "-d 8.8.8.0/24 -j REJECT", "-d 100.64.0.0/10 -j REJECT", "-d 192.168.0.0/16 -j REJECT", "-d 172.16.0.0/12 -j REJECT", "ip6tables", "-d 10.0.2.3", "--dport 53 -j ACCEPT"} {
		if !strings.Contains(rules, s) {
			t.Fatal(s)
		}
	}
	if strings.Count(rules, "--dport") != 1 || strings.Index(rules, "--dport") > strings.Index(rules, "-d 10.0.0.0/8") || !strings.HasSuffix(rules, "-A OUTPUT -o eth0 -j ACCEPT\n") {
		t.Fatal("rule order")
	}
}
