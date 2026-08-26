package load

func (s *Sensor) Snapshot() Reading { s.mu.RLock(); value := s.current; s.mu.RUnlock(); return value }
func (s *Sensor) History() []Reading {
	s.mu.RLock()
	out := append([]Reading(nil), s.history...)
	s.mu.RUnlock()
	return out
}
func (s *Sensor) ID() string { s.mu.RLock(); id := s.id; s.mu.RUnlock(); return id }
