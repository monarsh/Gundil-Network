package router

import (
	"net/netip"
	"testing"
)

func TestLookup(t *testing.T) {
	r := New()
	r.Set("a", netip.MustParseAddr("100.96.1.1"), []netip.Prefix{netip.MustParsePrefix("192.168.0.0/16")})
	r.Set("b", netip.MustParseAddr("100.96.1.2"), []netip.Prefix{netip.MustParsePrefix("192.168.5.0/24")})
	cases := map[string]string{"100.96.1.1": "a", "100.96.1.2": "b", "192.168.5.9": "b", "192.168.6.1": "a"}
	for ip, want := range cases {
		got, ok := r.Lookup(netip.MustParseAddr(ip))
		if !ok || got != want {
			t.Errorf("%s: got %q want %q", ip, got, want)
		}
	}
	if _, ok := r.Lookup(netip.MustParseAddr("8.8.8.8")); ok {
		t.Error("8.8.8.8 must not route")
	}
	if !r.Allowed("b", netip.MustParseAddr("192.168.5.3")) || r.Allowed("b", netip.MustParseAddr("100.96.1.1")) {
		t.Error("allowed check wrong")
	}
	r.Remove("b")
	if got, _ := r.Lookup(netip.MustParseAddr("192.168.5.9")); got != "a" {
		t.Errorf("after remove got %q", got)
	}
	if len(r.Subnets()) != 1 {
		t.Errorf("subnets: %v", r.Subnets())
	}
}

func TestPacketIPs(t *testing.T) {
	pkt := make([]byte, 20)
	pkt[0] = 0x45
	copy(pkt[12:], []byte{10, 0, 0, 1})
	copy(pkt[16:], []byte{10, 0, 0, 2})
	s, _ := SrcIP(pkt)
	d, _ := DstIP(pkt)
	if s.String() != "10.0.0.1" || d.String() != "10.0.0.2" {
		t.Fatal(s, d)
	}
	if _, ok := DstIP([]byte{0x60}); ok {
		t.Fatal("ipv6/short must fail")
	}
}
