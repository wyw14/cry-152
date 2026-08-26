package zone

import "fmt"

func NewGuard() *Guard {
	return &Guard{occupied: make(map[string]Occupancy), listeners: make(map[int]subscription)}
}

func (g *Guard) Subscribe(fn func(Occupancy)) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.nextID++
	g.listeners[g.nextID] = subscription{id: g.nextID, fn: fn, active: true}
	return g.nextID
}

func (g *Guard) Unsubscribe(id int) { g.mu.Lock(); delete(g.listeners, id); g.mu.Unlock() }

func (g *Guard) Publish(event Occupancy) error {
	g.mu.Lock()
	if g.closed {
		g.mu.Unlock()
		return fmt.Errorf("guard is closed")
	}
	g.occupied[event.ZoneID] = event
	listeners := make([]subscription, 0, len(g.listeners))
	for _, sub := range g.listeners {
		listeners = append(listeners, sub)
	}
	g.mu.Unlock()
	for _, sub := range listeners {
		if sub.active && sub.fn != nil {
			sub.fn(event)
		}
	}
	return nil
}

func (g *Guard) Enter(zone string, count int) error {
	return g.Publish(Occupancy{ZoneID: zone, Present: true, PersonCount: count})
}

func (g *Guard) Leave(zone string) error { return g.Publish(Occupancy{ZoneID: zone, Present: false}) }
