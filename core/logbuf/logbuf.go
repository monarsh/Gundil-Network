// Package logbuf keeps the newest log lines in memory so the app can show them.
package logbuf

import (
	"io"
	"log"
	"strings"
	"sync"
)

const maxLines = 500

type buffer struct {
	mu    sync.Mutex
	lines []string
	part  string
}

var (
	buf     = &buffer{}
	install sync.Once
)

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	text := b.part + string(p)
	parts := strings.Split(text, "\n")
	b.part = parts[len(parts)-1]
	for _, l := range parts[:len(parts)-1] {
		b.lines = append(b.lines, l)
	}
	if over := len(b.lines) - maxLines; over > 0 {
		b.lines = append([]string(nil), b.lines[over:]...)
	}
	return len(p), nil
}

// Install copies the standard logger output into the buffer. It is safe to call twice.
func Install() {
	install.Do(func() { log.SetOutput(io.MultiWriter(log.Writer(), buf)) })
}

// Lines returns a copy of the buffered lines, oldest first.
func Lines() []string {
	buf.mu.Lock()
	defer buf.mu.Unlock()
	return append([]string{}, buf.lines...)
}

// Clear removes all lines.
func Clear() {
	buf.mu.Lock()
	buf.lines = nil
	buf.mu.Unlock()
}
