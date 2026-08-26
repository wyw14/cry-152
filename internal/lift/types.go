package lift

import "sync"

type Device struct {
	ID        string
	mu        sync.RWMutex
	positions map[string]float64
	running   bool
}
type Executor struct{ device *Device }

func NewDevice(id string) *Device          { return &Device{ID: id, positions: make(map[string]float64)} }
func NewExecutor(device *Device) *Executor { return &Executor{device: device} }
