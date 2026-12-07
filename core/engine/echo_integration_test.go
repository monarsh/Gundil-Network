//go:build integration

package engine

import (
	"context"
	"encoding/binary"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/monarsh/gundil-network/core/config"
)

// TestEchoPeer runs a peer that answers ICMP echo requests, so a real gundild can ping it.
// Env: GUNDIL_KEY (network key), GUNDIL_SUBNETS (comma list advertised by this peer),
// GUNDIL_PING (an address this peer pings once a second), GUNDIL_SECONDS (run time).
func TestEchoPeer(t *testing.T) {
	key := os.Getenv("GUNDIL_KEY")
	if key == "" {
		t.Skip("GUNDIL_KEY not set")
	}
	c := config.Default()
	c.Name, c.NetworkKey = "echo-peer", key
	if s := os.Getenv("GUNDIL_SUBNETS"); s != "" {
		c.Subnets = strings.Split(s, ",")
	}
	d := newMemTun()
	e, err := New(c, &memPlat{dev: d}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	t.Logf("echo peer at %s", e.selfIP)
	dur := 120 * time.Second
	if s := os.Getenv("GUNDIL_SECONDS"); s != "" {
		v, _ := time.ParseDuration(s + "s")
		dur = v
	}
	var ping netip.Addr
	if s := os.Getenv("GUNDIL_PING"); s != "" {
		ping = netip.MustParseAddr(s)
	}
	end := time.After(dur)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	replies := 0
	seq := uint16(0)
	for {
		select {
		case <-end:
			if ping.IsValid() {
				t.Logf("got %d echo replies from %s", replies, ping)
				if replies == 0 {
					t.Fatal("no replies")
				}
			}
			return
		case <-tick.C:
			if ping.IsValid() {
				seq++
				d.in <- icmp(e.selfIP, ping, 8, seq)
			}
		case p := <-d.out:
			if len(p) < 28 || p[9] != 1 {
				continue
			}
			src := netip.AddrFrom4([4]byte(p[12:16]))
			dst := netip.AddrFrom4([4]byte(p[16:20]))
			switch p[20] {
			case 8: // echo request: answer it
				r := append([]byte(nil), p...)
				copy(r[12:16], p[16:20])
				copy(r[16:20], p[12:16])
				r[20] = 0
				fixICMP(r)
				fixIP(r)
				d.in <- r
				t.Logf("echo request %s -> %s answered", src, dst)
			case 0:
				replies++
				t.Logf("echo reply from %s", src)
			}
		}
	}
}

func icmp(src, dst netip.Addr, typ byte, seq uint16) []byte {
	p := make([]byte, 28)
	p[0], p[8], p[9] = 0x45, 64, 1
	binary.BigEndian.PutUint16(p[2:], 28)
	s, d := src.As4(), dst.As4()
	copy(p[12:], s[:])
	copy(p[16:], d[:])
	p[20] = typ
	binary.BigEndian.PutUint16(p[24:], 0x4744)
	binary.BigEndian.PutUint16(p[26:], seq)
	fixICMP(p)
	fixIP(p)
	return p
}

func csum(b []byte) uint16 {
	var s uint32
	for i := 0; i+1 < len(b); i += 2 {
		s += uint32(binary.BigEndian.Uint16(b[i:]))
	}
	if len(b)%2 == 1 {
		s += uint32(b[len(b)-1]) << 8
	}
	for s>>16 != 0 {
		s = s&0xffff + s>>16
	}
	return ^uint16(s)
}

func fixIP(p []byte) {
	p[10], p[11] = 0, 0
	binary.BigEndian.PutUint16(p[10:], csum(p[:20]))
}

func fixICMP(p []byte) {
	p[22], p[23] = 0, 0
	binary.BigEndian.PutUint16(p[22:], csum(p[20:]))
}
