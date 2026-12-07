// Package signal exchanges encrypted signaling messages over public Nostr relays.
package signal

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/monarsh/gundil-network/core/crypto"
	"github.com/nbd-wtf/go-nostr"
)

// Kind is the ephemeral Nostr event kind for Gundil signaling.
// Relays forward ephemeral events (20000-29999) but do not store them.
const Kind = 21477

// Message types.
const (
	TypeAnnounce = "announce"
	TypeOffer    = "offer"
	TypeAnswer   = "answer"
	TypeBye      = "bye"
)

// Message is the encrypted payload of one Nostr event.
type Message struct {
	Type    string   `json:"type"`
	To      string   `json:"to,omitempty"`
	Name    string   `json:"name,omitempty"`
	IP      string   `json:"ip,omitempty"`
	Subnets []string `json:"subnets,omitempty"`
	Version string   `json:"version,omitempty"`
	OS      string   `json:"os,omitempty"`
	Session string   `json:"session,omitempty"`
	SDP     string   `json:"sdp,omitempty"`
	Time    int64    `json:"time"`
}

// RelayStatus is the state of one relay.
type RelayStatus struct {
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	LastError string `json:"lastError,omitempty"`
}

// Handler receives messages from other peers. from is the sender public key.
type Handler func(from string, m Message)

// Client is a signaling client.
type Client struct {
	secrets *crypto.NetworkSecrets
	sk, pk  string
	relays  []string
	handler Handler

	pool   *nostr.SimplePool
	ctx    context.Context
	cancel context.CancelFunc

	mu     sync.Mutex
	seen   map[string]time.Time
	status map[string]*RelayStatus
}

// New makes a client. Call Start to connect.
func New(secrets *crypto.NetworkSecrets, sk string, relays []string, h Handler) (*Client, error) {
	pk, err := nostr.GetPublicKey(sk)
	if err != nil {
		return nil, err
	}
	c := &Client{secrets: secrets, sk: sk, pk: pk, relays: relays, handler: h,
		seen: map[string]time.Time{}, status: map[string]*RelayStatus{}}
	for _, r := range relays {
		c.status[r] = &RelayStatus{URL: r}
	}
	return c, nil
}

// PublicKey returns the own public key.
func (c *Client) PublicKey() string { return c.pk }

// Start connects to the relays and starts the subscription.
func (c *Client) Start(parent context.Context) {
	c.ctx, c.cancel = context.WithCancel(parent)
	c.pool = nostr.NewSimplePool(c.ctx)
	go c.subscribeLoop()
	go c.gcLoop()
}

// Stop disconnects from all relays.
func (c *Client) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
	if c.pool != nil {
		c.pool.Close("stop")
	}
}

func (c *Client) subscribeLoop() {
	for c.ctx.Err() == nil {
		since := nostr.Timestamp(time.Now().Add(-60 * time.Second).Unix())
		filter := nostr.Filter{
			Kinds: []int{Kind},
			Tags:  nostr.TagMap{"t": []string{c.secrets.ID}},
			Since: &since,
		}
		ch := c.pool.SubscribeMany(c.ctx, c.relays, filter)
		for ev := range ch {
			c.handleEvent(ev)
		}
		// All relays closed the subscription. Retry after a short wait.
		select {
		case <-c.ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func (c *Client) handleEvent(ev nostr.RelayEvent) {
	if ev.Event == nil || ev.PubKey == c.pk || ev.Kind != Kind {
		return
	}
	if ev.Relay != nil {
		c.setStatus(ev.Relay.URL, nil)
	}
	c.mu.Lock()
	if _, dup := c.seen[ev.ID]; dup {
		c.mu.Unlock()
		return
	}
	c.seen[ev.ID] = time.Now()
	c.mu.Unlock()

	if ok, err := ev.CheckSignature(); !ok || err != nil {
		return
	}
	plain, err := c.secrets.Open(ev.Content)
	if err != nil {
		return // not for this network key
	}
	var m Message
	if err := json.Unmarshal(plain, &m); err != nil {
		return
	}
	if m.To != "" && m.To != c.pk {
		return
	}
	if d := time.Since(time.Unix(m.Time, 0)); d > 2*time.Minute || d < -2*time.Minute {
		return // replay or bad clock
	}
	c.handler(ev.PubKey, m)
}

// Send publishes a message to all relays in the background.
func (c *Client) Send(m Message) { c.send(m) }

// SendWait publishes a message and waits until the first relay accepts it or timeout passes.
func (c *Client) SendWait(m Message, timeout time.Duration) {
	done := c.send(m)
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(timeout):
	}
}

func (c *Client) send(m Message) chan struct{} {
	if c.ctx == nil || c.ctx.Err() != nil {
		return nil
	}
	m.Time = time.Now().Unix()
	plain, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	content, err := c.secrets.Seal(plain)
	if err != nil {
		return nil
	}
	ev := nostr.Event{
		Kind:      Kind,
		CreatedAt: nostr.Now(),
		Tags:      nostr.Tags{{"t", c.secrets.ID}},
		Content:   content,
	}
	if err := ev.Sign(c.sk); err != nil {
		log.Printf("signal: sign: %v", err)
		return nil
	}
	done := make(chan struct{})
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
		defer cancel()
		var once sync.Once
		for res := range c.pool.PublishMany(ctx, c.relays, ev) {
			c.setStatus(res.RelayURL, res.Error)
			if res.Error == nil {
				once.Do(func() { close(done) })
			}
		}
		once.Do(func() { close(done) })
	}()
	return done
}

func (c *Client) setStatus(url string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.status[url]
	if !ok {
		return
	}
	s.OK = err == nil
	if err != nil {
		s.LastError = err.Error()
	} else {
		s.LastError = ""
	}
}

// Status returns the state of every relay.
func (c *Client) Status() []RelayStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]RelayStatus, 0, len(c.relays))
	for _, r := range c.relays {
		out = append(out, *c.status[r])
	}
	return out
}

func (c *Client) gcLoop() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-t.C:
			c.mu.Lock()
			for id, at := range c.seen {
				if time.Since(at) > 5*time.Minute {
					delete(c.seen, id)
				}
			}
			c.mu.Unlock()
		}
	}
}
