package zone

import "sync"

type Occupancy struct {
	ZoneID      string
	Present     bool
	PersonCount int
}
type callback func(Occupancy)
type subscription struct {
	id     int
	fn     callback
	active bool
}

type Guard struct {
	mu        sync.RWMutex
	occupied  map[string]Occupancy
	nextID    int
	listeners map[int]subscription
	closed    bool
}
