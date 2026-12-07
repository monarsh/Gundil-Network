// Package router maps destination IPs to peers.
package router

import (
	"net/netip"
	"sort"
	"sync"
)

type route struct {
	prefix netip.Prefix
	peer   string
}

// Table is a concurrency-safe routing table.
type Table struct {
	mu     sync.RWMutex
	hosts  map[netip.Addr]string
	routes []route // sorted by prefix length, longest first
}

// New returns an empty table.
func New() *Table { return &Table{hosts: map[netip.Addr]string{}} }

// Set replaces all entries for one peer.
func (t *Table) Set(peer string, ip netip.Addr, subnets []netip.Prefix) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.removeLocked(peer)
	if ip.IsValid() {
		t.hosts[ip] = peer
	}
	for _, p := range subnets {
		t.routes = append(t.routes, route{p.Masked(), peer})
	}
	sort.SliceStable(t.routes, func(i, j int) bool { return t.routes[i].prefix.Bits() > t.routes[j].prefix.Bits() })
}

// Remove deletes all entries for one peer.
func (t *Table) Remove(peer string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.removeLocked(peer)
}

func (t *Table) removeLocked(peer string) {
	for ip, p := range t.hosts {
		if p == peer {
			delete(t.hosts, ip)
		}
	}
	out := t.routes[:0]
	for _, r := range t.routes {
		if r.peer != peer {
			out = append(out, r)
		}
	}
	t.routes = out
}

// Lookup returns the peer for dst. Host entries win over subnets,
// and longer prefixes win over shorter prefixes.
func (t *Table) Lookup(dst netip.Addr) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if p, ok := t.hosts[dst]; ok {
		return p, true
	}
	for _, r := range t.routes {
		if r.prefix.Contains(dst) {
			return r.peer, true
		}
	}
	return "", false
}

// Allowed reports if peer may send packets with source src.
func (t *Table) Allowed(peer string, src netip.Addr) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.hosts[src] == peer {
		return true
	}
	for _, r := range t.routes {
		if r.peer == peer && r.prefix.Contains(src) {
			return true
		}
	}
	return false
}

// Subnets returns all subnet routes (for OS route setup).
func (t *Table) Subnets() []netip.Prefix {
	t.mu.RLock()
	defer t.mu.RUnlock()
	seen := map[netip.Prefix]bool{}
	var out []netip.Prefix
	for _, r := range t.routes {
		if !seen[r.prefix] {
			seen[r.prefix] = true
			out = append(out, r.prefix)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}

// DstIP reads the IPv4 destination of a raw IP packet.
func DstIP(pkt []byte) (netip.Addr, bool) {
	if len(pkt) < 20 || pkt[0]>>4 != 4 {
		return netip.Addr{}, false
	}
	return netip.AddrFrom4([4]byte(pkt[16:20])), true
}

// SrcIP reads the IPv4 source of a raw IP packet.
func SrcIP(pkt []byte) (netip.Addr, bool) {
	if len(pkt) < 20 || pkt[0]>>4 != 4 {
		return netip.Addr{}, false
	}
	return netip.AddrFrom4([4]byte(pkt[12:16])), true
}
