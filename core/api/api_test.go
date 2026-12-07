package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/engine"
)

func newSvc(t *testing.T) *Service {
	s, err := NewService(config.NewStore(filepath.Join(t.TempDir(), "c.json")), func() engine.Platform { return nil })
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestConfigFlow(t *testing.T) {
	s := newSvc(t)
	code, b := s.Handle("GET", "/api/config", nil)
	if code != 200 {
		t.Fatal(string(b))
	}
	c := &config.Config{}
	_ = json.Unmarshal(b, c)
	c.NetworkKey = "test-network-key"
	c.Subnets = []string{"10.9.0.1/24"}
	nb, _ := json.Marshal(c)
	code, b = s.Handle("PUT", "/api/config", nb)
	if code != 200 || !strings.Contains(string(b), "10.9.0.0/24") {
		t.Fatalf("%d %s", code, b)
	}
	c.Subnets = []string{"bad"}
	nb, _ = json.Marshal(c)
	if code, _ = s.Handle("PUT", "/api/config", nb); code != 400 {
		t.Fatal("bad subnet must fail")
	}
	code, b = s.Handle("GET", "/api/status", nil)
	if code != 200 || !strings.Contains(string(b), `"configured":true`) {
		t.Fatal(string(b))
	}
}

func TestHTTPGuard(t *testing.T) {
	h := newSvc(t).Handler()
	r := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("missing header must be forbidden")
	}
	r.Header.Set(HeaderName, "1")
	r.Header.Set("Origin", "http://evil.example")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("browser origin must be forbidden")
	}
	r.Header.Del("Origin")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
