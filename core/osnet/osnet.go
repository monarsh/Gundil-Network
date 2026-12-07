// Package osnet sets up the tunnel interface, routes and subnet routing on desktop systems.
package osnet

import (
	"fmt"
	"net/netip"
	"os/exec"
	"strings"
)

// MTU of the tunnel. It leaves room for DTLS, SCTP and TURN headers.
const MTU = 1280

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func diff(old, new []netip.Prefix) (add, del []netip.Prefix) {
	o := map[netip.Prefix]bool{}
	n := map[netip.Prefix]bool{}
	for _, p := range old {
		o[p] = true
	}
	for _, p := range new {
		n[p] = true
		if !o[p] {
			add = append(add, p)
		}
	}
	for _, p := range old {
		if !n[p] {
			del = append(del, p)
		}
	}
	return
}
