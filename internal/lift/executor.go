package lift

import (
	"context"
	"github.com/wyw14/cry-152/internal/model"
	"time"
)

func (e *Executor) Execute(ctx context.Context, motion model.Motion) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(motion.Duration):
		e.device.mu.Lock()
		e.device.positions[motion.DeviceID] = motion.Target
		e.device.running = true
		e.device.mu.Unlock()
		return nil
	}
}

func (e *Executor) Position(device string) float64 {
	e.device.mu.RLock()
	value := e.device.positions[device]
	e.device.mu.RUnlock()
	return value
}

func (e *Executor) Running() bool {
	e.device.mu.RLock()
	value := e.device.running
	e.device.mu.RUnlock()
	return value
}
