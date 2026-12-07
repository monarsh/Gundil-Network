// Package config stores the settings of one Gundil peer.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/nbd-wtf/go-nostr"
)

// ICEServer is one STUN or TURN server.
type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// Config is the persisted peer configuration.
type Config struct {
	Name         string      `json:"name"`
	NetworkKey   string      `json:"networkKey"`
	PrivateKey   string      `json:"privateKey"`
	Relays       []string    `json:"relays"`
	ICEServers   []ICEServer `json:"iceServers"`
	Subnets      []string    `json:"subnets"`      // advertised local subnets (subnet router)
	AcceptRoutes bool        `json:"acceptRoutes"` // install routes to subnets of other peers
	WantRunning  bool        `json:"wantRunning"`
	Schema       int         `json:"schema"` // config format version, see CurrentSchema
}

// CurrentSchema is the config format version. Load migrates older files.
//   - 2: drop the dead openrelay TURN server, add freestun.net, accept routes by default.
const CurrentSchema = 2

// DefaultRelays are free public Nostr relays.
var DefaultRelays = []string{
	"wss://relay.damus.io",
	"wss://nos.lol",
	"wss://relay.nostr.band",
	"wss://relay.snort.social",
	"wss://relay.primal.net",
}

// DefaultICEServers are free public STUN and TURN servers.
var DefaultICEServers = []ICEServer{
	{URLs: []string{"stun:stun.l.google.com:19302", "stun:stun1.l.google.com:19302"}},
	{URLs: []string{"stun:stun.cloudflare.com:3478"}},
	{URLs: []string{"stun:stun.nextcloud.com:443"}},
	{
		URLs:       []string{"turn:freestun.net:3478", "turn:freestun.net:3478?transport=tcp"},
		Username:   "free",
		Credential: "free",
	},
}

// Default returns a new config with a new identity.
func Default() *Config {
	host, _ := os.Hostname()
	if host == "" {
		host = "peer"
	}
	return &Config{
		Name:       host,
		PrivateKey: nostr.GeneratePrivateKey(),
		Relays:     append([]string(nil), DefaultRelays...),
		ICEServers: append([]ICEServer(nil), DefaultICEServers...),
		Subnets:    []string{},
		// A peer only uses shared subnets when this is true; most users expect it.
		AcceptRoutes: true,
		Schema:       CurrentSchema,
	}
}

// Validate checks the config and normalizes the subnets.
func (c *Config) Validate() error {
	c.Schema = CurrentSchema
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return errors.New("name is empty")
	}
	if len(c.Name) > 63 {
		return errors.New("name is longer than 63 characters")
	}
	if _, err := nostr.GetPublicKey(c.PrivateKey); err != nil {
		return fmt.Errorf("private key: %w", err)
	}
	if len(c.Relays) == 0 {
		return errors.New("at least one relay is necessary")
	}
	for i, r := range c.Relays {
		r = strings.TrimSpace(r)
		if !strings.HasPrefix(r, "wss://") && !strings.HasPrefix(r, "ws://") {
			return fmt.Errorf("relay %q must start with wss://", r)
		}
		c.Relays[i] = r
	}
	out := []string{}
	for _, s := range c.Subnets {
		p, err := ParseSubnet(s)
		if err != nil {
			return err
		}
		out = append(out, p.String())
	}
	c.Subnets = out
	return nil
}

// ParseSubnet parses an IPv4 CIDR and rejects unsafe values.
func ParseSubnet(s string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(s))
	if err != nil {
		return p, fmt.Errorf("subnet %q: %w", s, err)
	}
	p = p.Masked()
	if !p.Addr().Is4() {
		return p, fmt.Errorf("subnet %q: only IPv4 is supported", s)
	}
	if p.Bits() < 8 {
		return p, fmt.Errorf("subnet %q: prefix must be /8 or longer", s)
	}
	if p.Overlaps(netip.MustParsePrefix("100.96.0.0/16")) {
		return p, fmt.Errorf("subnet %q overlaps the overlay network 100.96.0.0/16", s)
	}
	return p, nil
}

// PublicKey returns the hex public key of the config identity.
func (c *Config) PublicKey() string {
	pk, _ := nostr.GetPublicKey(c.PrivateKey)
	return pk
}

// Clone returns a deep copy.
func (c *Config) Clone() *Config {
	b, _ := json.Marshal(c)
	n := &Config{}
	_ = json.Unmarshal(b, n)
	return n
}

// Store loads and saves a config file.
type Store struct {
	mu   sync.Mutex
	path string
}

// NewStore returns a store for the file at path.
func NewStore(path string) *Store { return &Store{path: path} }

// Load reads the config, or creates a default config.
func (s *Store) Load() (*Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		c := Default()
		return c, s.saveLocked(c)
	}
	if err != nil {
		return nil, err
	}
	c := &Config{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", s.path, err)
	}
	if c.PrivateKey == "" {
		c.PrivateKey = nostr.GeneratePrivateKey()
	}
	if len(c.Relays) == 0 {
		c.Relays = append([]string(nil), DefaultRelays...)
	}
	if c.ICEServers == nil {
		c.ICEServers = append([]ICEServer(nil), DefaultICEServers...)
	}
	if c.Subnets == nil {
		c.Subnets = []string{}
	}
	if c.Schema < CurrentSchema {
		migrate(c)
		if err := s.saveLocked(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Save writes the config with owner-only permissions.
func (s *Store) Save(c *Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(c)
}

func (s *Store) saveLocked(c *Config) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// migrate brings an older config to CurrentSchema.
func migrate(c *Config) {
	if c.Schema < 2 {
		var ice []ICEServer
		dead := false
		for _, srv := range c.ICEServers {
			keep := true
			for _, u := range srv.URLs {
				if strings.Contains(u, "openrelay.metered.ca") {
					keep, dead = false, true
				}
			}
			if keep {
				ice = append(ice, srv)
			}
		}
		if dead {
			ice = append(ice, DefaultICEServers[len(DefaultICEServers)-1])
		}
		if ice == nil {
			ice = []ICEServer{}
		}
		c.ICEServers = ice
		c.AcceptRoutes = true
	}
	c.Schema = CurrentSchema
}
