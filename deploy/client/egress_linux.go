package main

import (
	"errors"
	"net"
	"net/netip"
	"regexp"
	"time"
)

func startEgress(trialName string) (string, func(), error) {
	fail := errors.New("LAN隔離を準備できないため、ブラウザを起動しませんでした。")
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", nil, fail
	}
	var local []netip.Prefix
	for _, a := range addrs {
		p, e := netip.ParsePrefix(a.String())
		if e != nil {
			return "", nil, fail
		}
		local = append(local, p)
	}
	valid := regexp.MustCompile("^[a-f0-9]{64}$")
	network, err := dockerOutput(15*time.Second, "network", "create", "--driver", "bridge", "--label", owner, trialName+"-net")
	if err != nil || !valid.MatchString(network) {
		return "", nil, fail
	}
	id, err := dockerOutput(20*time.Second, "run", "--rm", "-d", "--pull=never", "--label", owner, "--hostname", trialName, "--network", network, "--cap-drop=ALL", "--entrypoint", "/bin/sleep", image, "infinity")
	stop := func() {
		if valid.MatchString(id) {
			dockerOutput(6*time.Second, "stop", "-t", "1", id)
		}
		dockerOutput(6*time.Second, "network", "rm", network)
	}
	if err != nil || !valid.MatchString(id) {
		stop()
		return "", nil, fail
	}
	ns := "container:" + id
	// No profile, GPU or host mounts. Wait for successful exit before attaching Chromium.
	_, err = dockerOutput(25*time.Second, "run", "--rm", "--pull=never", "--network", ns, "--cap-drop=ALL", "--cap-add=NET_ADMIN", "--entrypoint", "/bin/sh", image, "-ec", guardScript(local))
	if err != nil {
		stop()
		return "", nil, fail
	}
	return ns, stop, nil
}
