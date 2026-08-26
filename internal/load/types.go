package load

import (
	"github.com/google/uuid"
	"sync"
	"time"
)

type Reading struct {
	ID       uuid.UUID
	SensorID string
	Value    float64
	At       time.Time
}
type Sensor struct {
	mu      sync.RWMutex
	id      string
	current Reading
	reader  func() (float64, error)
	backoff time.Duration
	history []Reading
}
type Receiver struct{ sensor *Sensor }
