package brake

import (
	"github.com/google/uuid"
	"sync"
)

type Proof struct {
	ID        uuid.UUID
	SessionID uuid.UUID
	DeviceID  string
	Ready     bool
}
type subscriber struct {
	name string
	ch   chan Proof
}
type Coordinator struct {
	mu          sync.RWMutex
	subscribers map[string]subscriber
	shared      chan Proof
	history     []Proof
}
