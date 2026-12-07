//go:build linux && !android

package osnet

import (
	"errors"
	"net/netip"
	"os"
	"strings"

	"golang.zx2c4.com/wireguard/tun"
)

// DevName is the name of the tunnel interface.
const DevName = "gundil0"

// Desktop is the Linux platform.
type Desktop struct {
	dev     tun.Device
	routes  []netip.Prefix
	nat     []netip.Prefix
	forward bool
}

// NewDesktop returns the platform for this OS.
func NewDesktop() *Desktop { return &Desktop{} }

// OpenTUN creates and configures the tunnel interface.
func (d *Desktop) OpenTUN(ip netip.Addr, routes []netip.Prefix) (tun.Device, error) {
	if os.Geteuid() != 0 {
		return nil, errors.New("gundild must run as root to create the tunnel")
	}
	dev, err := tun.CreateTUN(DevName, MTU)
	if err != nil {
		return nil, err
	}
	d.dev = dev
	_ = run("ip", "addr", "flush", "dev", DevName)
	if err := run("ip", "addr", "add", netip.PrefixFrom(ip, 16).String(), "dev", DevName); err != nil {
		dev.Close()
		return nil, err
	}
	if err := run("ip", "link", "set", "dev", DevName, "mtu", "1280", "up"); err != nil {
		dev.Close()
		return nil, err
	}
	d.routes = nil
	if _, err := d.SetRoutes(routes); err != nil {
		return dev, err
	}
	return dev, nil
}

// SetRoutes installs routes to subnets of other peers through the tunnel.
func (d *Desktop) SetRoutes(routes []netip.Prefix) (tun.Device, error) {
	add, del := diff(d.routes, routes)
	var errs []error
	for _, p := range del {
		_ = run("ip", "route", "del", p.String(), "dev", DevName)
	}
	for _, p := range add {
		if err := run("ip", "route", "replace", p.String(), "dev", DevName, "metric", "500"); err != nil {
			errs = append(errs, err)
		}
	}
	d.routes = routes
	return nil, errors.Join(errs...)
}

// natRule is the iptables MASQUERADE rule for one subnet.
func natRule(p netip.Prefix) []string {
	return []string{"-t", "nat", "POSTROUTING", "-s", "100.96.0.0/16", "-d", p.String(),
		"-m", "comment", "--comment", "gundil", "-j", "MASQUERADE"}
}

var forwardRules = [][]string{
	{"-t", "filter", "FORWARD", "-i", DevName, "-m", "comment", "--comment", "gundil", "-j", "ACCEPT"},
	{"-t", "filter", "FORWARD", "-o", DevName, "-m", "conntrack", "--ctstate", "RELATED,ESTABLISHED",
		"-m", "comment", "--comment", "gundil", "-j", "ACCEPT"},
}

func ipt(op string, rule []string) error {
	// rule[0:2] is "-t table", rule[2] is the chain.
	args := append([]string{"-w", rule[0], rule[1], op, rule[2]}, rule[3:]...)
	return run("iptables", args...)
}

func iptEnsure(rule []string, insert bool) error {
	if ipt("-C", rule) == nil {
		return nil
	}
	if insert {
		return ipt("-I", rule)
	}
	return ipt("-A", rule)
}

// SetSubnetRouter shares local subnets with the overlay network.
func (d *Desktop) SetSubnetRouter(subnets []netip.Prefix) error {
	add, del := diff(d.nat, subnets)
	for _, p := range del {
		_ = ipt("-D", natRule(p))
	}
	var errs []error
	if len(subnets) > 0 {
		if err := os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1"), 0o644); err != nil {
			errs = append(errs, err)
		}
		for _, r := range forwardRules {
			if err := iptEnsure(r, true); err != nil {
				errs = append(errs, err)
			}
		}
		d.forward = true
	} else if d.forward {
		for _, r := range forwardRules {
			_ = ipt("-D", r)
		}
		d.forward = false
	}
	for _, p := range add {
		if err := iptEnsure(natRule(p), false); err != nil {
			errs = append(errs, err)
		}
	}
	d.nat = subnets
	err := errors.Join(errs...)
	if err != nil && strings.Contains(err.Error(), "executable file not found") {
		return errors.New("subnet router needs iptables: install the iptables package")
	}
	return err
}

// SubnetRouterSupported reports if this OS can share local subnets.
func (d *Desktop) SubnetRouterSupported() bool { return true }

// Close removes all rules and routes.
func (d *Desktop) Close() {
	_ = d.SetSubnetRouter(nil)
	_, _ = d.SetRoutes(nil)
}
