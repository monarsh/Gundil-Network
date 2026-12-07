// Package peer makes WebRTC connections that carry raw IP packets.
package peer

import (
	"errors"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/crypto"
	"github.com/pion/ice/v4"
	"github.com/pion/webrtc/v4"
)

// Path types shown to the user.
const (
	PathNone   = "none"
	PathLAN    = "direct-lan"
	PathDirect = "direct-stun"
	PathRelay  = "relay-turn"
)

const (
	maxBuffered   = 1 << 20         // drop packets above 1 MiB of queued data
	gatherTimeout = 8 * time.Second // most STUN answers come in 1-5 s
	// After the first public (srflx) candidate, wait only this long for more.
	// A dead TURN server then does not hold every offer for the full timeout.
	srflxGrace = 1500 * time.Millisecond
)

// Factory makes peer connections with one shared configuration.
type Factory struct {
	api *webrtc.API
	cfg webrtc.Configuration
}

// NewFactory builds a factory from the ICE server list.
func NewFactory(servers []config.ICEServer) *Factory {
	se := webrtc.SettingEngine{}
	// Do not offer candidates on our own tunnel interface or overlay addresses.
	se.SetInterfaceFilter(func(name string) bool {
		n := strings.ToLower(name)
		return !strings.HasPrefix(n, "gundil") && !strings.HasPrefix(n, "tun")
	})
	se.SetIPFilter(func(ip net.IP) bool {
		a, ok := netipFrom(ip)
		return !ok || !crypto.OverlayPrefix.Contains(a)
	})
	se.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	se.SetICETimeouts(8*time.Second, 25*time.Second, 2*time.Second)
	cfg := webrtc.Configuration{}
	for _, s := range servers {
		cfg.ICEServers = append(cfg.ICEServers, webrtc.ICEServer{
			URLs: s.URLs, Username: s.Username, Credential: s.Credential,
		})
	}
	return &Factory{api: webrtc.NewAPI(webrtc.WithSettingEngine(se)), cfg: cfg}
}

// Conn is one connection to a remote peer.
type Conn struct {
	pc *webrtc.PeerConnection

	mu       sync.Mutex
	closed   bool
	dc       *webrtc.DataChannel
	srflx    chan struct{} // closed at the first srflx candidate
	srflxHit sync.Once
	onPacket func([]byte)
	onState  func(webrtc.PeerConnectionState)
	onOpen   func(string)
}

// Callbacks of a connection.
type Callbacks struct {
	OnPacket func([]byte)
	OnState  func(webrtc.PeerConnectionState)
	OnOpen   func(path string) // the data channel opened
}

func (f *Factory) newConn(cb Callbacks) (*Conn, error) {
	pc, err := f.api.NewPeerConnection(f.cfg)
	if err != nil {
		return nil, err
	}
	c := &Conn{pc: pc, onPacket: cb.OnPacket, onState: cb.OnState, onOpen: cb.OnOpen,
		srflx: make(chan struct{})}
	pc.OnICECandidate(func(cand *webrtc.ICECandidate) {
		if cand != nil && cand.Typ == webrtc.ICECandidateTypeSrflx {
			c.srflxHit.Do(func() { close(c.srflx) })
		}
	})
	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		if c.onState != nil {
			c.onState(s)
		}
	})
	return c, nil
}

func (c *Conn) attach(dc *webrtc.DataChannel) {
	c.mu.Lock()
	c.dc = dc
	c.mu.Unlock()
	dc.OnOpen(func() {
		if c.onOpen != nil {
			c.onOpen(c.Path())
		}
	})
	dc.OnMessage(func(m webrtc.DataChannelMessage) {
		if !m.IsString && c.onPacket != nil && !c.isClosed() {
			c.onPacket(m.Data)
		}
	})
}

// gather waits until ICE gathering is done and returns the full SDP.
func (c *Conn) gather() (string, error) {
	done := webrtc.GatheringCompletePromise(c.pc)
	timeout := time.NewTimer(gatherTimeout)
	defer timeout.Stop()
	select {
	case <-done:
	case <-timeout.C:
		// Use what we have; a slow or dead TURN server must not hold the offer.
	case <-c.srflx:
		select {
		case <-done:
		case <-timeout.C:
		case <-time.After(srflxGrace):
		}
	}
	ld := c.pc.LocalDescription()
	if ld == nil {
		return "", errors.New("no local description")
	}
	return ld.SDP, nil
}

// Offer makes a new connection and returns it with the offer SDP.
func (f *Factory) Offer(cb Callbacks) (*Conn, string, error) {
	c, err := f.newConn(cb)
	if err != nil {
		return nil, "", err
	}
	ordered := false
	retrans := uint16(0)
	dc, err := c.pc.CreateDataChannel("ip", &webrtc.DataChannelInit{Ordered: &ordered, MaxRetransmits: &retrans})
	if err != nil {
		c.Close()
		return nil, "", err
	}
	c.attach(dc)
	offer, err := c.pc.CreateOffer(nil)
	if err == nil {
		err = c.pc.SetLocalDescription(offer)
	}
	if err != nil {
		c.Close()
		return nil, "", err
	}
	sdp, err := c.gather()
	if err != nil {
		c.Close()
		return nil, "", err
	}
	return c, sdp, nil
}

// Accept answers a remote offer.
func (f *Factory) Accept(offerSDP string, cb Callbacks) (*Conn, string, error) {
	c, err := f.newConn(cb)
	if err != nil {
		return nil, "", err
	}
	c.pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		if dc.Label() == "ip" {
			c.attach(dc)
		}
	})
	err = c.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offerSDP})
	var ans webrtc.SessionDescription
	if err == nil {
		ans, err = c.pc.CreateAnswer(nil)
	}
	if err == nil {
		err = c.pc.SetLocalDescription(ans)
	}
	if err != nil {
		c.Close()
		return nil, "", err
	}
	sdp, err := c.gather()
	if err != nil {
		c.Close()
		return nil, "", err
	}
	return c, sdp, nil
}

// SetAnswer applies the remote answer on the offering side.
func (c *Conn) SetAnswer(sdp string) error {
	if c.pc.SignalingState() != webrtc.SignalingStateHaveLocalOffer {
		return nil // duplicate answer from another relay
	}
	return c.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: sdp})
}

// Send queues one IP packet. It returns false if the packet was dropped.
func (c *Conn) Send(pkt []byte) bool {
	c.mu.Lock()
	dc, closed := c.dc, c.closed
	c.mu.Unlock()
	if closed || dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen || dc.BufferedAmount() > maxBuffered {
		return false
	}
	return dc.Send(pkt) == nil
}

// Open reports if packets can flow.
func (c *Conn) Open() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.dc != nil && c.dc.ReadyState() == webrtc.DataChannelStateOpen
}

// State returns the connection state.
func (c *Conn) State() webrtc.PeerConnectionState { return c.pc.ConnectionState() }

// Path returns how packets flow: LAN, NAT traversal with STUN, or TURN relay.
func (c *Conn) Path() string {
	sctp := c.pc.SCTP()
	if sctp == nil || sctp.Transport() == nil || sctp.Transport().ICETransport() == nil {
		return PathNone
	}
	pair, err := sctp.Transport().ICETransport().GetSelectedCandidatePair()
	if err != nil || pair == nil || pair.Local == nil || pair.Remote == nil {
		return PathNone
	}
	switch {
	case pair.Local.Typ == webrtc.ICECandidateTypeRelay || pair.Remote.Typ == webrtc.ICECandidateTypeRelay:
		return PathRelay
	case pair.Local.Typ == webrtc.ICECandidateTypeHost && pair.Remote.Typ == webrtc.ICECandidateTypeHost:
		return PathLAN
	default:
		return PathDirect
	}
}

// RTT returns the round trip time in milliseconds, or 0 if unknown.
func (c *Conn) RTT() float64 {
	for _, s := range c.pc.GetStats() {
		if p, ok := s.(webrtc.ICECandidatePairStats); ok && p.Nominated && p.CurrentRoundTripTime > 0 {
			return p.CurrentRoundTripTime * 1000
		}
	}
	return 0
}

func (c *Conn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Close ends the connection. It returns at once: pion can take a minute to
// close (for example while a TURN allocation is still trying), and the caller
// often holds the engine lock.
func (c *Conn) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()
	go func() { _ = c.pc.Close() }()
}
