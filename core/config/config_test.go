package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTrip(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "c.json"))
	c, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	c.Subnets = []string{"192.168.1.7/24"}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.Subnets[0] != "192.168.1.0/24" {
		t.Fatalf("subnet not masked: %v", c.Subnets)
	}
	if err := s.Save(c); err != nil {
		t.Fatal(err)
	}
	d, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if d.PrivateKey != c.PrivateKey || d.Subnets[0] != "192.168.1.0/24" {
		t.Fatal("round trip mismatch")
	}
}

func TestParseSubnet(t *testing.T) {
	for _, bad := range []string{"x", "10.0.0.0/4", "100.96.1.0/24", "fd00::/64"} {
		if _, err := ParseSubnet(bad); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
	if _, err := ParseSubnet("10.1.0.0/16"); err != nil {
		t.Error(err)
	}
}

func TestMigrateSchema2(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	old := `{"name":"a","networkKey":"12345678","privateKey":"` + nostrTestKey(t) + `","relays":["wss://x"],` +
		`"iceServers":[{"urls":["stun:s:1"]},{"urls":["turn:openrelay.metered.ca:80"],"username":"u","credential":"c"}],` +
		`"subnets":[],"acceptRoutes":false}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := NewStore(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.AcceptRoutes || c.Schema != CurrentSchema || len(c.ICEServers) != 2 ||
		c.ICEServers[1].URLs[0] != "turn:freestun.net:3478" {
		t.Fatalf("not migrated: %+v", c)
	}
}

func nostrTestKey(_ *testing.T) string { return Default().PrivateKey }
