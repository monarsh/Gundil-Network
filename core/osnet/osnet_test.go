package osnet

import (
	"net/netip"
	"testing"
)

func TestDiff(t *testing.T) {
	a := netip.MustParsePrefix("10.0.0.0/24")
	b := netip.MustParsePrefix("10.0.1.0/24")
	c := netip.MustParsePrefix("10.0.2.0/24")
	add, del := diff([]netip.Prefix{a, b}, []netip.Prefix{b, c})
	if len(add) != 1 || add[0] != c || len(del) != 1 || del[0] != a {
		t.Fatalf("add=%v del=%v", add, del)
	}
}
