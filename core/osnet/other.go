//go:build !windows && !(linux && !android)

package osnet

import (
	"errors"
	"net/netip"

	"golang.zx2c4.com/wireguard/tun"
)

// DevName is the name of the tunnel interface.
const DevName = "gundil0"

// Desktop is a stub for systems without desktop support.
type Desktop struct{}

// NewDesktop returns the stub platform.
func NewDesktop() *Desktop { return &Desktop{} }

var errUnsupported = errors.New("this OS is not supported by gundild")

// OpenTUN is not supported.
func (d *Desktop) OpenTUN(netip.Addr, []netip.Prefix) (tun.Device, error) { return nil, errUnsupported }

// SetRoutes is not supported.
func (d *Desktop) SetRoutes([]netip.Prefix) (tun.Device, error) { return nil, errUnsupported }

// SetSubnetRouter is not supported.
func (d *Desktop) SetSubnetRouter([]netip.Prefix) error { return errUnsupported }

// SubnetRouterSupported reports false.
func (d *Desktop) SubnetRouterSupported() bool { return false }

// Close does nothing.
func (d *Desktop) Close() {}
