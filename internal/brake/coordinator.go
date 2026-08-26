package brake

import (
	"github.com/google/uuid"
	"time"
)

// proofBufferSize bounds the per-subscriber backlog so a slow consumer cannot
// wedge the publisher while fast consumers keep receiving live proofs.
const proofBufferSize = 32

func NewCoordinator() *Coordinator {
	return &Coordinator{subscribers: make(map[string]subscriber), history: make([]Proof, 0, 32)}
}

// Subscribe registers a named consumer and returns a channel that receives
// every published Proof. Each subscriber gets its own dedicated channel so a
// proof is broadcast to all consumers rather than handed to whichever one
// happens to drain the channel first.
func (c *Coordinator) Subscribe(name string) <-chan Proof {
	c.mu.Lock()
	defer c.mu.Unlock()
	sub, ok := c.subscribers[name]
	if ok {
		return sub.ch
	}
	ch := make(chan Proof, proofBufferSize)
	c.subscribers[name] = subscriber{name: name, ch: ch}
	return ch
}

// Publish records the proof and fans it out to every subscriber's channel.
// Sends are non-blocking: a full or stalled subscriber is skipped (and
// dropped) so it cannot block the publisher and starve the remaining
// consumers. This keeps a brake-ready event from turning into a competing
// queue where only one of the planner or audit ever observes it.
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
		select {
		case sub.ch <- proof:
		default:
		}
	}
	return proof
}

// Await waits for a proof on ch, falling back to the most recent history when
// the publish already happened before the caller started listening. Without
// the fallback a subscriber that subscribes after Publish can block forever,
// which is what stranded the next cue waiting on a brake proof that had
// already been broadcast.
func (c *Coordinator) Await(ch <-chan Proof, timeout time.Duration) (Proof, bool) {
	select {
	case proof := <-ch:
		return proof, true
	default:
	}
	latest := c.Latest()
	if latest.Ready {
		return latest, true
	}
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

// Latest returns the most recently published proof, or the zero Proof when
// nothing has been published yet.
func (c *Coordinator) Latest() Proof {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.history) == 0 {
		return Proof{}
	}
	return c.history[len(c.history)-1]
}
