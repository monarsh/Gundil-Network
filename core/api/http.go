package api

import (
	"io"
	"net/http"
	"time"
)

// DefaultAddr is where the desktop daemon listens. It is loopback only.
const DefaultAddr = "127.0.0.1:41641"

// HeaderName must be present on every request. Browsers cannot add it to
// cross-site requests without a CORS preflight, which this server never allows.
const HeaderName = "X-Gundil"

// Handler returns the HTTP handler for the service.
func (s *Service) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(HeaderName) == "" || r.Header.Get("Origin") != "" {
			http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, `{"error":"read"}`, http.StatusBadRequest)
			return
		}
		code, out := s.Handle(r.Method, r.URL.Path, body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write(out)
	})
}

// Serve listens on addr until the server fails.
func (s *Service) Serve(addr string) error {
	srv := &http.Server{Addr: addr, Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
