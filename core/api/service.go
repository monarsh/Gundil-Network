// Package api exposes the peer controls as JSON, over HTTP (desktop) or direct calls (Android).
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/monarsh/gundil-network/core"
	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/crypto"
	"github.com/monarsh/gundil-network/core/engine"
	"github.com/monarsh/gundil-network/core/logbuf"
)

// Service owns the config and the running engine.
type Service struct {
	store    *config.Store
	platform func() engine.Platform

	mu      sync.Mutex
	cfg     *config.Config
	eng     *engine.Engine
	attempt int
	lastErr string
}

// NewService loads the config. platform makes a new Platform for each start.
func NewService(store *config.Store, platform func() engine.Platform) (*Service, error) {
	logbuf.Install()
	cfg, err := store.Load()
	if err != nil {
		return nil, err
	}
	return &Service{store: store, platform: platform, cfg: cfg}, nil
}

// StatusResponse is returned by GET /api/status.
type StatusResponse struct {
	Version    string         `json:"version"`
	Running    bool           `json:"running"`
	Configured bool           `json:"configured"`
	Network    string         `json:"network,omitempty"` // short fingerprint of the network key
	Error      string         `json:"error,omitempty"`
	Engine     *engine.Status `json:"engine,omitempty"`
}

// Status returns the current state.
func (s *Service) Status() StatusResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := StatusResponse{Version: core.Version, Running: s.eng != nil, Error: s.lastErr,
		Configured: s.cfg.NetworkKey != "", Network: crypto.Fingerprint(s.cfg.NetworkKey)}
	if s.eng != nil {
		st := s.eng.Status()
		r.Engine = &st
	}
	return r
}

// Config returns a copy of the config.
func (s *Service) Config() *config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg.Clone()
}

// SetConfig validates, saves and applies a new config.
func (s *Service) SetConfig(c *config.Config) error {
	s.mu.Lock()
	if c.PrivateKey == "" {
		c.PrivateKey = s.cfg.PrivateKey
	}
	c.WantRunning = s.cfg.WantRunning
	if err := c.Validate(); err != nil {
		s.mu.Unlock()
		return err
	}
	if err := s.store.Save(c); err != nil {
		s.mu.Unlock()
		return err
	}
	keyChanged := c.PrivateKey != s.cfg.PrivateKey || c.NetworkKey != s.cfg.NetworkKey
	s.cfg = c.Clone()
	running := s.eng != nil
	if keyChanged {
		s.attempt = 0
	}
	s.mu.Unlock()
	if running {
		log.Printf("service: settings changed, restarting")
		s.Down(false)
		return s.Up()
	}
	return nil
}

// Up starts the engine.
func (s *Service) Up() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.eng != nil {
		return nil
	}
	if s.cfg.NetworkKey == "" {
		return errors.New("set a network key first")
	}
	eng, err := engine.New(s.cfg, s.platform(), s.attempt)
	if err != nil {
		s.lastErr = err.Error()
		return err
	}
	eng.OnCollision(func() {
		s.mu.Lock()
		s.attempt++
		s.mu.Unlock()
		s.Down(false)
		_ = s.Up()
	})
	if err := eng.Start(context.Background()); err != nil {
		s.lastErr = err.Error()
		return err
	}
	s.eng = eng
	s.lastErr = ""
	if !s.cfg.WantRunning {
		s.cfg.WantRunning = true
		_ = s.store.Save(s.cfg)
	}
	return nil
}

// Down stops the engine. If remember is true, the peer stays down after a restart.
func (s *Service) Down(remember bool) {
	s.mu.Lock()
	eng := s.eng
	s.eng = nil
	if remember && s.cfg.WantRunning {
		s.cfg.WantRunning = false
		_ = s.store.Save(s.cfg)
	}
	s.mu.Unlock()
	if eng != nil {
		eng.Stop()
	}
}

// AutoStart starts the engine if it was running before.
func (s *Service) AutoStart() {
	s.mu.Lock()
	want := s.cfg.WantRunning && s.cfg.NetworkKey != ""
	s.mu.Unlock()
	if !want {
		return
	}
	for i := 0; i < 5; i++ {
		if err := s.Up(); err == nil {
			return
		} else {
			log.Printf("autostart: %v", err)
		}
		time.Sleep(3 * time.Second)
	}
}

// Handle runs one API call. It is shared by HTTP and the Android binding.
func (s *Service) Handle(method, path string, body []byte) (int, []byte) {
	ok := func(v any) (int, []byte) {
		b, _ := json.Marshal(v)
		return http.StatusOK, b
	}
	fail := func(code int, err error) (int, []byte) {
		b, _ := json.Marshal(map[string]string{"error": err.Error()})
		return code, b
	}
	switch method + " " + path {
	case "GET /api/status":
		return ok(s.Status())
	case "GET /api/config":
		return ok(s.Config())
	case "PUT /api/config", "POST /api/config":
		c := &config.Config{}
		if err := json.Unmarshal(body, c); err != nil {
			return fail(http.StatusBadRequest, err)
		}
		if err := s.SetConfig(c); err != nil {
			return fail(http.StatusBadRequest, err)
		}
		return ok(s.Config())
	case "POST /api/up":
		log.Printf("service: start requested")
		if err := s.Up(); err != nil {
			return fail(http.StatusConflict, err)
		}
		return ok(s.Status())
	case "POST /api/down":
		log.Printf("service: stop requested")
		s.Down(true)
		return ok(s.Status())
	case "GET /api/logs":
		return ok(map[string]any{"lines": logbuf.Lines()})
	case "POST /api/logs/clear":
		logbuf.Clear()
		return ok(map[string]any{"lines": []string{}})
	case "GET /api/newkey":
		return ok(map[string]string{"key": crypto.RandomKey()})
	case "GET /api/defaults":
		return ok(map[string]any{"relays": config.DefaultRelays, "iceServers": config.DefaultICEServers})
	}
	return fail(http.StatusNotFound, errors.New("unknown call"))
}
