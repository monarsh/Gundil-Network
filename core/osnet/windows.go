//go:build windows

package osnet

import (
	"errors"
	"net/netip"

	"golang.zx2c4.com/wireguard/tun"
)

// DevName is the name of the tunnel adapter.
const DevName = "Gundil"

// Desktop is the Windows platform.
type Desktop struct {
	ip     netip.Addr
	routes []netip.Prefix
}

// NewDesktop returns the platform for this OS.
func NewDesktop() *Desktop { return &Desktop{} }

// OpenTUN creates the Wintun adapter and sets its address.
// wintun.dll must be in the same folder as gundild.exe.
func (d *Desktop) OpenTUN(ip netip.Addr, routes []netip.Prefix) (tun.Device, error) {
	dev, err := tun.CreateTUN(DevName, MTU)
	if err != nil {
		return nil, err
	}
	d.ip = ip
	if err := run("netsh", "interface", "ipv4", "set", "address", "name="+DevName, "source=static",
		"address="+ip.String(), "mask=255.255.0.0", "gateway=none"); err != nil {
		dev.Close()
		return nil, err
	}
	_ = run("netsh", "interface", "ipv4", "set", "subinterface", DevName, "mtu=1280", "store=active")
	d.routes = nil
	_, err = d.SetRoutes(routes)
	return dev, err
}

// SetRoutes installs routes to subnets of other peers through the adapter.
func (d *Desktop) SetRoutes(routes []netip.Prefix) (tun.Device, error) {
	add, del := diff(d.routes, routes)
	for _, p := range del {
		_ = run("netsh", "interface", "ipv4", "delete", "route", p.String(), DevName)
	}
	var errs []error
	for _, p := range add {
		if err := run("netsh", "interface", "ipv4", "add", "route", p.String(), DevName,
			"nexthop=0.0.0.0", "metric=500", "store=active"); err != nil {
			errs = append(errs, err)
		}
	}
	d.routes = routes
	return nil, errors.Join(errs...)
}

// SetSubnetRouter is not supported on Windows.
func (d *Desktop) SetSubnetRouter(subnets []netip.Prefix) error {
	if len(subnets) > 0 {
		return errors.New("subnet router is supported on Linux only")
	}
	return nil
}

// SubnetRouterSupported reports if this OS can share local subnets.
func (d *Desktop) SubnetRouterSupported() bool { return false }

// Close removes routes.
func (d *Desktop) Close() { _, _ = d.SetRoutes(nil) }
