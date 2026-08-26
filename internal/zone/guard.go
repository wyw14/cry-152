package zone

func (g *Guard) SafeForMotion(zone string) bool {
	g.mu.RLock()
	state := g.occupied[zone]
	g.mu.RUnlock()
	return !state.Present && state.PersonCount == 0
}

func (g *Guard) Active() []Occupancy {
	g.mu.RLock()
	out := make([]Occupancy, 0, len(g.occupied))
	for _, item := range g.occupied {
		if item.Present {
			out = append(out, item)
		}
	}
	g.mu.RUnlock()
	return out
}

func (g *Guard) CloseSession() {
	g.mu.Lock()
	g.closed = true
	g.listeners = make(map[int]subscription)
	g.mu.Unlock()
}

func (g *Guard) OpenSession() { g.mu.Lock(); g.closed = false; g.mu.Unlock() }
