package api

import (
	"sync"
	"time"
)

// pace lets agentBurst things through per agentWindow.
type pace struct {
	mu   sync.Mutex
	last []time.Time
}

func (p *pace) allow(now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for len(p.last) > 0 && now.Sub(p.last[0]) >= agentWindow {
		p.last = p.last[1:]
	}
	if len(p.last) >= agentBurst {
		return false
	}
	p.last = append(p.last, now)
	return true
}
