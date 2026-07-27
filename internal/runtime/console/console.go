// Package console implements core.ConsoleHub: a per-server pub/sub for log
// lines with a bounded history buffer for late subscribers.
package console

import (
	"sync"

	"minego/internal/core"
)

const historyCap = 500 // lines kept per server for replay to new subscribers

// Hub fans out log lines to subscribers and retains recent history.
type Hub struct {
	mu   sync.RWMutex
	subs map[string]map[chan core.LogLine]struct{}
	hist map[string][]core.LogLine
}

func New() *Hub {
	return &Hub{
		subs: map[string]map[chan core.LogLine]struct{}{},
		hist: map[string][]core.LogLine{},
	}
}

// Publish records the line in history and delivers it to all subscribers.
// Delivery is non-blocking: a slow subscriber drops lines rather than stalling
// the server's stdout pump.
func (h *Hub) Publish(id string, line core.LogLine) {
	h.mu.Lock()
	defer h.mu.Unlock()
	hs := append(h.hist[id], line)
	if len(hs) > historyCap {
		hs = hs[len(hs)-historyCap:]
	}
	h.hist[id] = hs
	for ch := range h.subs[id] {
		select {
		case ch <- line:
		default: // ponytail: drop on backpressure; console is best-effort
		}
	}
}

// Subscribe returns a channel of future lines and a cancel func to release it.
func (h *Hub) Subscribe(id string) (<-chan core.LogLine, func()) {
	ch := make(chan core.LogLine, 256)
	h.mu.Lock()
	if h.subs[id] == nil {
		h.subs[id] = map[chan core.LogLine]struct{}{}
	}
	h.subs[id][ch] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs[id], ch)
			h.mu.Unlock()
			close(ch)
		})
	}
	return ch, cancel
}

// History returns a copy of the retained lines for a server.
func (h *Hub) History(id string) []core.LogLine {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]core.LogLine, len(h.hist[id]))
	copy(out, h.hist[id])
	return out
}
