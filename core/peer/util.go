package peer

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
)

func netipFrom(ip net.IP) (netip.Addr, bool) {
	a, ok := netip.AddrFromSlice(ip)
	return a.Unmap(), ok
}

// CandidateSummary counts the ICE candidate types in an SDP, for example "host=2 srflx=1 relay=0".
func CandidateSummary(sdp string) string {
	n := map[string]int{}
	for _, line := range strings.Split(sdp, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "a=candidate:") {
			continue
		}
		f := strings.Fields(line)
		for i := 0; i+1 < len(f); i++ {
			if f[i] == "typ" {
				n[f[i+1]]++
				break
			}
		}
	}
	return fmt.Sprintf("host=%d srflx=%d relay=%d", n["host"], n["srflx"]+n["prflx"], n["relay"])
}
