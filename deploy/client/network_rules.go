package main

import "net/netip"

func guardScript(local []netip.Prefix) string { return networkRules(local, false) }

func windowsRules(local []netip.Prefix, allowInternet bool) string {
	if !allowInternet {
		return loopbackRules
	}
	return networkRules(local, true)
}

func networkRules(local []netip.Prefix, wsl bool) string {
	script := loopbackRules + `iptables -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
`
	if wsl {
		// slirp4netns exposes its DNS forwarder inside the private namespace only.
		script += `for proto in udp tcp; do
 iptables -A OUTPUT -o eth0 -d 10.0.2.3 -p "$proto" --dport 53 -j ACCEPT
done
`
	}
	blocked := []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/3"}
	for _, p := range local {
		if p.Addr().Is4() {
			blocked = append(blocked, p.Masked().String())
		}
	}
	for _, cidr := range blocked {
		script += "iptables -A OUTPUT -d " + cidr + " -j REJECT\n"
	}
	return script + "iptables -A OUTPUT -o eth0 -j ACCEPT\n"
}

const loopbackRules = `set -eu
for tool in iptables ip6tables; do
 "$tool" -P INPUT DROP
 "$tool" -P FORWARD DROP
 "$tool" -P OUTPUT DROP
 "$tool" -A INPUT -i lo -j ACCEPT
 "$tool" -A OUTPUT -o lo -j ACCEPT
done
`
