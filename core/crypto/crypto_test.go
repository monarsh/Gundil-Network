package crypto

import "testing"

func TestSealOpen(t *testing.T) {
	a, err := Derive("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Derive("correct horse battery")
	if a.ID != b.ID {
		t.Fatal("same key must give same ID")
	}
	ct, err := a.Seal([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	pt, err := b.Open(ct)
	if err != nil || string(pt) != "hello" {
		t.Fatalf("open failed: %v %q", err, pt)
	}
	c, _ := Derive("another key here")
	if _, err := c.Open(ct); err == nil {
		t.Fatal("wrong key must fail")
	}
	if c.ID == a.ID {
		t.Fatal("different keys must give different IDs")
	}
}

func TestShortKey(t *testing.T) {
	if _, err := Derive("short"); err == nil {
		t.Fatal("short key must fail")
	}
}

func TestOverlayIP(t *testing.T) {
	ip := OverlayIP("abc", 0)
	if !OverlayPrefix.Contains(ip) {
		t.Fatalf("%v not in overlay prefix", ip)
	}
	if ip != OverlayIP("abc", 0) {
		t.Fatal("must be stable")
	}
	if OverlayIP("abc", 1) == ip {
		t.Fatal("attempt must change the address")
	}
	for i := 0; i < 2000; i++ {
		b := OverlayIP(RandomKey(), 0).As4()
		if b[3] == 0 || b[3] == 255 {
			t.Fatalf("bad last octet %v", b)
		}
	}
}
