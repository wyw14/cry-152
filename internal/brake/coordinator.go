package brake

import (
	"github.com/google/uuid"
	"time"
)

func NewCoordinator() *Coordinator {
	return &Coordinator{subscribers: make(map[string]subscriber), shared: make(chan Proof, 32), history: make([]Proof, 0, 32)}
}

func (c *Coordinator) Subscribe(name string) <-chan Proof {
	c.mu.Lock()
	ch := make(chan Proof, 8)
	c.subscribers[name] = subscriber{name: name, ch: ch}
	c.mu.Unlock()
	return ch
}

func (c *Coordinator) Publish(session uuid.UUID, device string, ready bool) Proof {
	proof := Proof{ID: uuid.New(), SessionID: session, DeviceID: device, Ready: ready}
	c.mu.Lock()
	c.history = append(c.history, proof)
	subscribers := make([]subscriber, 0, len(c.subscribers))
	for _, sub := range c.subscribers {
		subscribers = append(subscribers, sub)
	}
	c.mu.Unlock()
	for _, sub := range subscribers {
		sub.ch <- proof
	}
	return proof
}

func (c *Coordinator) Await(ch <-chan Proof, timeout time.Duration) (Proof, bool) {
	select {
	case proof := <-ch:
		return proof, true
	case <-time.After(timeout):
		return Proof{}, false
	}
}

func (c *Coordinator) History() []Proof {
	c.mu.RLock()
	out := append([]Proof(nil), c.history...)
	c.mu.RUnlock()
	return out
}
