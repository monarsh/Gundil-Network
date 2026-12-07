// Package mobile is the gomobile binding used by the Android app.
//
// Build: gomobile bind -target=android -androidapi 24 -o gundil.aar ./mobile
package mobile

import (
	"errors"
	"log"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"

	"github.com/monarsh/gundil-network/core"
	"github.com/monarsh/gundil-network/core/api"
	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/engine"
	"golang.zx2c4.com/wireguard/tun"
)

// Platform is implemented in Kotlin by the VpnService.
type Platform interface {
	// Establish creates (or re-creates) the VPN interface with the address ip
	// and comma-separated CIDR routes. It returns the tun file descriptor, or -1.
	// Go takes ownership of the descriptor.
	Establish(ip string, routes string) int
	// Release closes the VPN interface.
	Release()
}

var (
	mu   sync.Mutex
	svc  *api.Service
	plat Platform
)

// Version returns the core version.
func Version() string { return core.Version }

// Init loads the config from dataDir. Call it once per process.
func Init(dataDir string) error {
	mu.Lock()
	defer mu.Unlock()
	if svc != nil {
		return nil
	}
	// gomobile removes the time from log lines; the Logs tab needs it.
	log.SetFlags(log.LstdFlags)
	s, err := api.NewService(config.NewStore(filepath.Join(dataDir, "config.json")), func() engine.Platform {
		mu.Lock()
		defer mu.Unlock()
		return &androidPlatform{p: plat}
	})
	if err != nil {
		return err
	}
	svc = s
	return nil
}

// Log writes one line to the core log (shown in the Logs tab).
func Log(msg string) { log.Print(msg) }

// SetPlatform sets the VpnService callbacks. Call it before POST /api/up.
func SetPlatform(p Platform) {
	mu.Lock()
	plat = p
	mu.Unlock()
}

// Call runs one API call (same paths as the desktop HTTP API) and returns JSON.
func Call(method, path, body string) string {
	mu.Lock()
	s := svc
	mu.Unlock()
	if s == nil {
		return `{"error":"core not initialized"}`
	}
	_, out := s.Handle(method, path, []byte(body))
	return string(out)
}

type androidPlatform struct {
	p  Platform
	ip netip.Addr
}

func (a *androidPlatform) establish(routes []netip.Prefix) (tun.Device, error) {
	if a.p == nil {
		return nil, errors.New("VPN service is not running")
	}
	rs := make([]string, 0, len(routes))
	for _, r := range routes {
		rs = append(rs, r.String())
	}
	fd := a.p.Establish(a.ip.String(), strings.Join(rs, ","))
	if fd < 0 {
		return nil, errors.New("VPN permission denied or interface failed")
	}
	return tunFromFD(fd)
}

func (a *androidPlatform) OpenTUN(ip netip.Addr, routes []netip.Prefix) (tun.Device, error) {
	a.ip = ip
	return a.establish(routes)
}

func (a *androidPlatform) SetRoutes(routes []netip.Prefix) (tun.Device, error) {
	return a.establish(routes)
}

func (a *androidPlatform) SetSubnetRouter(subnets []netip.Prefix) error {
	if len(subnets) > 0 {
		return errors.New("subnet router is supported on Linux only")
	}
	return nil
}

func (a *androidPlatform) SubnetRouterSupported() bool { return false }

func (a *androidPlatform) Close() {
	if a.p != nil {
		a.p.Release()
	}
}
