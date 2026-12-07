// Package engine runs one Gundil peer: signaling, peer connections, routing and the tunnel.
package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/netip"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/monarsh/gundil-network/core"
	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/crypto"
	"github.com/monarsh/gundil-network/core/peer"
	"github.com/monarsh/gundil-network/core/router"
	"github.com/monarsh/gundil-network/core/signal"
	"github.com/pion/webrtc/v4"
	"golang.zx2c4.com/wireguard/tun"
)

const (
	announceEvery = 30 * time.Second
	peerTimeout   = 95 * time.Second
	offerTimeout  = 45 * time.Second // wait this long for a connection before a new offer
	tunOffset     = 16               // headroom for the Linux virtio header
)

// Platform creates the tunnel and changes OS routes.
// SetRoutes may return a new device (Android must re-create the VPN interface).
type Platform interface {
	OpenTUN(ip netip.Addr, routes []netip.Prefix) (tun.Device, error)
	SetRoutes(routes []netip.Prefix) (tun.Device, error)
	SetSubnetRouter(subnets []netip.Prefix) error
	SubnetRouterSupported() bool
	Close()
}

type remote struct {
	key, name, os, version string
	ip                     netip.Addr
	subnets                []netip.Prefix
	lastSeen               time.Time
	conn                   *peer.Conn
	session                string
	offerAt                time.Time
	rx, tx                 atomic.Uint64
}

// Engine is one running peer.
type Engine struct {
	cfg     *config.Config
	plat    Platform
	pk      string
	attempt int
	selfIP  netip.Addr
	subnets []netip.Prefix

	secrets *crypto.NetworkSecrets
	sig     *signal.Client
	fac     *peer.Factory
	table   *router.Table

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	devMu  sync.RWMutex
	dev    tun.Device
	routes []netip.Prefix

	mu           sync.Mutex
	peers        map[string]*remote
	lastReply    time.Time
	warning      string
	onCollision  func()
	collisionHit bool
}

// New makes an engine. attempt selects the overlay address (see crypto.OverlayIP).
func New(cfg *config.Config, plat Platform, attempt int) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	secrets, err := crypto.Derive(cfg.NetworkKey)
	if err != nil {
		return nil, err
	}
	e := &Engine{
		cfg: cfg.Clone(), plat: plat, attempt: attempt, secrets: secrets,
		fac: peer.NewFactory(cfg.ICEServers), table: router.New(), peers: map[string]*remote{},
	}
	e.pk = cfg.PublicKey()
	e.selfIP = crypto.OverlayIP(e.pk, attempt)
	for _, s := range e.cfg.Subnets {
		p, _ := config.ParseSubnet(s)
		e.subnets = append(e.subnets, p)
	}
	return e, nil
}

// OnCollision sets a function that runs when this peer must change its overlay address.
func (e *Engine) OnCollision(f func()) { e.onCollision = f }

// Start opens the tunnel and connects to the network.
func (e *Engine) Start(parent context.Context) error {
	e.ctx, e.cancel = context.WithCancel(parent)
	dev, err := e.plat.OpenTUN(e.selfIP, nil)
	if err != nil {
		e.cancel()
		return err
	}
	e.dev = dev
	if len(e.subnets) > 0 {
		if !e.plat.SubnetRouterSupported() {
			e.setWarning("subnet router is supported on Linux only; local subnets are not shared")
			e.subnets = nil
		} else if err := e.plat.SetSubnetRouter(e.subnets); err != nil {
			e.setWarning("subnet router: " + err.Error())
		}
	}
	sig, err := signal.New(e.secrets, e.cfg.PrivateKey, e.cfg.Relays, e.onSignal)
	if err != nil {
		e.Stop()
		return err
	}
	e.sig = sig
	sig.Start(e.ctx)
	e.wg.Add(2)
	go e.readLoop(dev)
	go e.loop()
	log.Printf("engine: started as %s (%s)", e.selfIP, e.pk[:12])
	return nil
}

// Stop disconnects and closes the tunnel.
func (e *Engine) Stop() {
	if e.cancel == nil {
		return
	}
	if e.sig != nil {
		e.sig.SendWait(signal.Message{Type: signal.TypeBye}, 2*time.Second)
	}
	e.cancel()
	if e.sig != nil {
		e.sig.Stop()
	}
	e.mu.Lock()
	for _, r := range e.peers {
		if r.conn != nil {
			r.conn.Close()
		}
	}
	e.peers = map[string]*remote{}
	e.mu.Unlock()
	e.plat.Close()
	e.devMu.Lock()
	if e.dev != nil {
		e.dev.Close()
		e.dev = nil
	}
	e.devMu.Unlock()
	e.wg.Wait()
	log.Printf("engine: stopped")
}

func (e *Engine) setWarning(w string) {
	e.mu.Lock()
	e.warning = w
	e.mu.Unlock()
	log.Printf("engine: %s", w)
}

func (e *Engine) announceMsg(t string) signal.Message {
	subs := make([]string, 0, len(e.subnets))
	for _, p := range e.subnets {
		subs = append(subs, p.String())
	}
	return signal.Message{
		Type: t, Name: e.cfg.Name, IP: e.selfIP.String(), Subnets: subs,
		Version: core.Version, OS: platformName(),
	}
}

func platformName() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}

func (e *Engine) loop() {
	defer e.wg.Done()
	e.sig.Send(e.announceMsg(signal.TypeAnnounce))
	ann := time.NewTicker(announceEvery)
	maint := time.NewTicker(5 * time.Second)
	defer ann.Stop()
	defer maint.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ann.C:
			e.sig.Send(e.announceMsg(signal.TypeAnnounce))
		case <-maint.C:
			e.maintain()
		}
	}
}

// maintain expires silent peers, retries failed connections and updates routes.
func (e *Engine) maintain() {
	e.mu.Lock()
	var retry []*remote
	for k, r := range e.peers {
		if time.Since(r.lastSeen) > peerTimeout {
			log.Printf("engine: peer %s (%s) timed out", r.name, r.ip)
			if r.conn != nil {
				r.conn.Close()
			}
			delete(e.peers, k)
			e.table.Remove(k)
			continue
		}
		if e.needOffer(r) {
			retry = append(retry, r)
		}
	}
	e.mu.Unlock()
	for _, r := range retry {
		e.startOffer(r)
	}
	e.updateRoutes()
}

// needOffer reports if this side must (re)start a connection. Caller holds e.mu.
// The peer with the lower public key always makes the offer.
func (e *Engine) needOffer(r *remote) bool {
	if e.pk >= r.key {
		return false
	}
	if r.conn == nil {
		return time.Since(r.offerAt) > offerTimeout || r.offerAt.IsZero()
	}
	switch r.conn.State() {
	case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
		return true
	case webrtc.PeerConnectionStateConnected:
		return false
	}
	return !r.conn.Open() && time.Since(r.offerAt) > offerTimeout
}

func (e *Engine) updateRoutes() {
	var want []netip.Prefix
	if e.cfg.AcceptRoutes {
		for _, p := range e.table.Subnets() {
			if !e.ownSubnet(p) {
				want = append(want, p)
			}
		}
	}
	e.devMu.Lock()
	same := len(want) == len(e.routes)
	for i := 0; same && i < len(want); i++ {
		same = want[i] == e.routes[i]
	}
	if same {
		e.devMu.Unlock()
		return
	}
	e.routes = want
	e.devMu.Unlock()
	newDev, err := e.plat.SetRoutes(want)
	if err != nil {
		e.setWarning("routes: " + err.Error())
	}
	if newDev != nil {
		e.devMu.Lock()
		old := e.dev
		e.dev = newDev
		e.devMu.Unlock()
		if old != nil {
			old.Close()
		}
		e.wg.Add(1)
		go e.readLoop(newDev)
	}
}

func (e *Engine) ownSubnet(p netip.Prefix) bool {
	for _, s := range e.subnets {
		if s.Overlaps(p) {
			return true
		}
	}
	return false
}

func newSession() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (e *Engine) callbacks(key string) peer.Callbacks {
	return peer.Callbacks{
		OnPacket: func(pkt []byte) { e.fromPeer(key, pkt) },
		OnState: func(s webrtc.PeerConnectionState) {
			log.Printf("engine: peer %s: %s", key[:12], s)
		},
		OnOpen: func(path string) {
			log.Printf("engine: peer %s: tunnel open, path %s", key[:12], path)
		},
	}
}

func (e *Engine) startOffer(r *remote) {
	e.mu.Lock()
	sess := newSession()
	r.session = sess
	r.offerAt = time.Now()
	if r.conn != nil {
		r.conn.Close()
		r.conn = nil
	}
	key := r.key
	e.mu.Unlock()
	go func() {
		conn, sdp, err := e.fac.Offer(e.callbacks(key))
		if err != nil {
			log.Printf("engine: offer to %s: %v", key[:12], err)
			return
		}
		e.mu.Lock()
		cur, ok := e.peers[key]
		if !ok || cur.session != sess || e.ctx.Err() != nil {
			e.mu.Unlock()
			conn.Close()
			return
		}
		cur.conn = conn
		// Count the timeout from the send, not from the start of ICE gathering.
		cur.offerAt = time.Now()
		e.mu.Unlock()
		log.Printf("engine: offer to %s sent (candidates: %s)", key[:12], peer.CandidateSummary(sdp))
		m := e.announceMsg(signal.TypeOffer)
		m.To, m.Session, m.SDP = key, sess, sdp
		e.sig.Send(m)
	}()
}

func (e *Engine) onSignal(from string, m signal.Message) {
	switch m.Type {
	case signal.TypeAnnounce:
		if r := e.learn(from, m); r != nil {
			e.mu.Lock()
			need := e.needOffer(r)
			e.mu.Unlock()
			if need {
				e.startOffer(r)
			}
		}
	case signal.TypeOffer:
		e.handleOffer(from, m)
	case signal.TypeAnswer:
		e.learn(from, m)
		e.mu.Lock()
		r := e.peers[from]
		var conn *peer.Conn
		if r != nil && r.session == m.Session {
			conn = r.conn
			// Give ICE the full timeout from the answer.
			r.offerAt = time.Now()
		}
		e.mu.Unlock()
		if conn != nil {
			log.Printf("engine: answer from %s (candidates: %s)", from[:12], peer.CandidateSummary(m.SDP))
			if err := conn.SetAnswer(m.SDP); err != nil {
				log.Printf("engine: answer from %s: %v", from[:12], err)
			}
		}
	case signal.TypeBye:
		e.mu.Lock()
		if r := e.peers[from]; r != nil {
			if r.conn != nil {
				r.conn.Close()
			}
			delete(e.peers, from)
			e.table.Remove(from)
		}
		e.mu.Unlock()
	}
}

// learn records peer details from a message. It returns nil if the peer is rejected.
func (e *Engine) learn(from string, m signal.Message) *remote {
	ip, err := netip.ParseAddr(m.IP)
	if err != nil || !crypto.OverlayPrefix.Contains(ip) {
		return nil
	}
	if ip == e.selfIP {
		if from < e.pk {
			e.mu.Lock()
			hit := e.collisionHit
			e.collisionHit = true
			e.mu.Unlock()
			if !hit && e.onCollision != nil {
				log.Printf("engine: address %s is used by %s; changing address", ip, from[:12])
				go e.onCollision()
			}
		}
		return nil
	}
	var subs []netip.Prefix
	for _, s := range m.Subnets {
		if p, err := config.ParseSubnet(s); err == nil {
			subs = append(subs, p)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	// Two peers with the same address: the lower key keeps it.
	for k, o := range e.peers {
		if k != from && o.ip == ip && k < from {
			return nil
		}
	}
	r, ok := e.peers[from]
	if !ok {
		r = &remote{key: from}
		e.peers[from] = r
		log.Printf("engine: new peer %s %s", m.Name, ip)
		if m.Type == signal.TypeAnnounce && time.Since(e.lastReply) > 3*time.Second {
			e.lastReply = time.Now()
			go e.sig.Send(e.announceMsg(signal.TypeAnnounce))
		}
	}
	r.name, r.os, r.version, r.ip, r.subnets = m.Name, m.OS, m.Version, ip, subs
	r.lastSeen = time.Now()
	e.table.Set(from, ip, subs)
	return r
}

func (e *Engine) handleOffer(from string, m signal.Message) {
	if e.pk < from {
		return // we are the offering side for this pair
	}
	r := e.learn(from, m)
	if r == nil {
		return
	}
	e.mu.Lock()
	if r.session == m.Session {
		// The same offer comes from every relay. Answer it once only, also while
		// the first answer is still gathering: a second answer makes a second
		// connection, and replies then go out on the connection the peer dropped.
		e.mu.Unlock()
		return
	}
	r.session = m.Session
	if r.conn != nil {
		r.conn.Close()
		r.conn = nil
	}
	e.mu.Unlock()
	log.Printf("engine: offer from %s %s (candidates: %s)", m.Name, from[:12], peer.CandidateSummary(m.SDP))
	go func() {
		conn, sdp, err := e.fac.Accept(m.SDP, e.callbacks(from))
		if err != nil {
			log.Printf("engine: accept from %s: %v", from[:12], err)
			return
		}
		e.mu.Lock()
		cur, ok := e.peers[from]
		if !ok || cur.session != m.Session || e.ctx.Err() != nil {
			e.mu.Unlock()
			conn.Close()
			return
		}
		cur.conn = conn
		e.mu.Unlock()
		log.Printf("engine: answer to %s sent (candidates: %s)", from[:12], peer.CandidateSummary(sdp))
		a := e.announceMsg(signal.TypeAnswer)
		a.To, a.Session, a.SDP = from, m.Session, sdp
		e.sig.Send(a)
	}()
}

// readLoop moves packets from the tunnel to peers.
func (e *Engine) readLoop(dev tun.Device) {
	defer e.wg.Done()
	n := dev.BatchSize()
	bufs := make([][]byte, n)
	sizes := make([]int, n)
	for i := range bufs {
		bufs[i] = make([]byte, 65535+tunOffset)
	}
	for {
		count, err := dev.Read(bufs, sizes, tunOffset)
		if err != nil {
			if e.ctx.Err() == nil && !errors.Is(err, tun.ErrTooManySegments) {
				e.devMu.RLock()
				current := e.dev == dev
				e.devMu.RUnlock()
				if current {
					log.Printf("engine: tun read: %v", err)
					time.Sleep(100 * time.Millisecond)
					continue
				}
			}
			if errors.Is(err, tun.ErrTooManySegments) {
				continue
			}
			return
		}
		for i := 0; i < count; i++ {
			e.toPeer(bufs[i][tunOffset : tunOffset+sizes[i]])
		}
	}
}

func (e *Engine) toPeer(pkt []byte) {
	dst, ok := router.DstIP(pkt)
	if !ok {
		return
	}
	key, ok := e.table.Lookup(dst)
	if !ok {
		return
	}
	e.mu.Lock()
	r := e.peers[key]
	var conn *peer.Conn
	if r != nil {
		conn = r.conn
	}
	e.mu.Unlock()
	if conn == nil {
		return
	}
	cp := make([]byte, len(pkt))
	copy(cp, pkt)
	if conn.Send(cp) {
		r.tx.Add(uint64(len(pkt)))
	}
}

// fromPeer writes a packet from a peer into the tunnel.
func (e *Engine) fromPeer(key string, pkt []byte) {
	src, ok := router.SrcIP(pkt)
	if !ok || !e.table.Allowed(key, src) {
		return
	}
	dst, _ := router.DstIP(pkt)
	if dst != e.selfIP && !e.ownSubnet(netip.PrefixFrom(dst, 32)) {
		return // only accept traffic for this peer or its shared subnets
	}
	e.mu.Lock()
	if r := e.peers[key]; r != nil {
		r.rx.Add(uint64(len(pkt)))
	}
	e.mu.Unlock()
	buf := make([]byte, tunOffset+len(pkt))
	copy(buf[tunOffset:], pkt)
	e.devMu.RLock()
	dev := e.dev
	e.devMu.RUnlock()
	if dev != nil {
		_, _ = dev.Write([][]byte{buf}, tunOffset)
	}
}

// PeerStatus is one peer as shown to the user.
type PeerStatus struct {
	Name     string   `json:"name"`
	Key      string   `json:"key"`
	IP       string   `json:"ip"`
	Subnets  []string `json:"subnets"`
	OS       string   `json:"os"`
	Version  string   `json:"version"`
	State    string   `json:"state"`
	Path     string   `json:"path"`
	RTTms    float64  `json:"rttMs"`
	LastSeen int64    `json:"lastSeenSec"`
	RxBytes  uint64   `json:"rxBytes"`
	TxBytes  uint64   `json:"txBytes"`
}

// Status is the engine state.
type Status struct {
	Name        string               `json:"name"`
	Key         string               `json:"key"`
	IP          string               `json:"ip"`
	Subnets     []string             `json:"subnets"`
	Routes      []string             `json:"routes"`
	OS          string               `json:"os"`
	Warning     string               `json:"warning,omitempty"`
	Relays      []signal.RelayStatus `json:"relays"`
	Peers       []PeerStatus         `json:"peers"`
	CanRouteLAN bool                 `json:"canRouteLan"`
}

// Status returns a snapshot of the engine state.
func (e *Engine) Status() Status {
	st := Status{Name: e.cfg.Name, Key: e.pk, IP: e.selfIP.String(), OS: platformName(),
		Subnets: []string{}, Routes: []string{}, Peers: []PeerStatus{}, CanRouteLAN: e.plat.SubnetRouterSupported()}
	for _, p := range e.subnets {
		st.Subnets = append(st.Subnets, p.String())
	}
	e.devMu.RLock()
	for _, p := range e.routes {
		st.Routes = append(st.Routes, p.String())
	}
	e.devMu.RUnlock()
	if e.sig != nil {
		st.Relays = e.sig.Status()
	}
	e.mu.Lock()
	st.Warning = e.warning
	for _, r := range e.peers {
		ps := PeerStatus{Name: r.name, Key: r.key, IP: r.ip.String(), OS: r.os, Version: r.version,
			State: "connecting", Path: peer.PathNone, Subnets: []string{},
			LastSeen: int64(time.Since(r.lastSeen).Seconds()), RxBytes: r.rx.Load(), TxBytes: r.tx.Load()}
		for _, p := range r.subnets {
			ps.Subnets = append(ps.Subnets, p.String())
		}
		if r.conn != nil {
			ps.State = r.conn.State().String()
			if r.conn.Open() {
				ps.State = "connected"
				ps.Path = r.conn.Path()
				ps.RTTms = r.conn.RTT()
			}
		}
		st.Peers = append(st.Peers, ps)
	}
	e.mu.Unlock()
	sort.Slice(st.Peers, func(i, j int) bool { return st.Peers[i].Name < st.Peers[j].Name })
	return st
}
