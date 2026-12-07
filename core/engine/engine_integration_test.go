//go:build integration

package engine

import (
	"context"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/crypto"
	"golang.zx2c4.com/wireguard/tun"
)

// memTun is an in-memory tun.Device.
type memTun struct {
	in     chan []byte // packets the OS "sends" into the tunnel
	out    chan []byte // packets written by the engine
	closed chan struct{}
}

func newMemTun() *memTun {
	return &memTun{in: make(chan []byte, 16), out: make(chan []byte, 16), closed: make(chan struct{})}
}
func (m *memTun) File() *os.File { return nil }
func (m *memTun) Read(bufs [][]byte, sizes []int, off int) (int, error) {
	select {
	case p := <-m.in:
		sizes[0] = copy(bufs[0][off:], p)
		return 1, nil
	case <-m.closed:
		return 0, os.ErrClosed
	}
}
func (m *memTun) Write(bufs [][]byte, off int) (int, error) {
	for _, b := range bufs {
		m.out <- append([]byte(nil), b[off:]...)
	}
	return len(bufs), nil
}
func (m *memTun) MTU() (int, error)         { return 1280, nil }
func (m *memTun) Name() (string, error)     { return "mem", nil }
func (m *memTun) Events() <-chan tun.Event { return nil }
func (m *memTun) Close() error {
	select {
	case <-m.closed:
	default:
		close(m.closed)
	}
	return nil
}
func (m *memTun) BatchSize() int { return 1 }

type memPlat struct{ dev *memTun }

func (p *memPlat) OpenTUN(netip.Addr, []netip.Prefix) (tun.Device, error) { return p.dev, nil }
func (p *memPlat) SetRoutes([]netip.Prefix) (tun.Device, error)         { return nil, nil }
func (p *memPlat) SetSubnetRouter([]netip.Prefix) error                   { return nil }
func (p *memPlat) SubnetRouterSupported() bool                            { return true }
func (p *memPlat) Close()                                                 {}

func packet(src, dst netip.Addr) []byte {
	p := make([]byte, 28)
	p[0] = 0x45
	p[9] = 1
	s, d := src.As4(), dst.As4()
	copy(p[12:], s[:])
	copy(p[16:], d[:])
	return p
}

func TestTwoPeers(t *testing.T) {
	key := crypto.RandomKey()
	mk := func(name string, subnets []string) (*Engine, *memTun) {
		c := config.Default()
		c.Name, c.NetworkKey, c.Subnets = name, key, subnets
		if r := os.Getenv("GUNDIL_RELAYS"); r != "" {
			c.Relays = []string{r}
		}
		d := newMemTun()
		e, err := New(c, &memPlat{dev: d}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		return e, d
	}
	a, da := mk("a", []string{"192.168.77.0/24"})
	defer a.Stop()
	b, db := mk("b", nil)
	defer b.Stop()

	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		sa, sb := a.Status(), b.Status()
		if len(sa.Peers) == 1 && len(sb.Peers) == 1 && sa.Peers[0].State == "connected" && sb.Peers[0].State == "connected" {
			t.Logf("connected: path=%s rtt=%.1fms", sa.Peers[0].Path, sa.Peers[0].RTTms)
			break
		}
		time.Sleep(time.Second)
	}
	if st := a.Status(); len(st.Peers) != 1 || st.Peers[0].State != "connected" {
		t.Fatalf("not connected: %+v relays=%+v", st.Peers, st.Relays)
	}
	// b -> a overlay address
	da2 := packet(b.selfIP, a.selfIP)
	db.in <- da2
	select {
	case got := <-da.out:
		if string(got) != string(da2) {
			t.Fatal("packet changed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("packet to peer IP not delivered")
	}
	// b -> subnet behind a
	lan := packet(b.selfIP, netip.MustParseAddr("192.168.77.9"))
	db.in <- lan
	select {
	case <-da.out:
	case <-time.After(5 * time.Second):
		t.Fatal("packet to subnet not delivered")
	}
	// reply from the LAN back to b
	da.in <- packet(netip.MustParseAddr("192.168.77.9"), b.selfIP)
	select {
	case <-db.out:
	case <-time.After(5 * time.Second):
		t.Fatal("reply from subnet not delivered")
	}
	// spoofed source must be dropped
	da.in <- packet(netip.MustParseAddr("10.1.1.1"), b.selfIP)
	select {
	case <-db.out:
		t.Fatal("spoofed packet accepted")
	case <-time.After(2 * time.Second):
	}
}
