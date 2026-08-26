package estop

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/model"
)

func NewController() *Controller                 { return &Controller{alarms: make(map[string]Alarm), armed: true} }
func (c *Controller) SetResetProbe(probe func()) { c.mu.Lock(); c.probe = probe; c.mu.Unlock() }
func (c *Controller) Trigger(kind, device string, value float64) model.SafetyEvent {
	event := model.SafetyEvent{ID: uuid.New(), Kind: kind, DeviceID: device, Value: value}
	c.mu.Lock()
	c.alarms[event.ID.String()] = Alarm{Event: event, Active: true}
	c.latched = true
	c.armed = false
	c.mu.Unlock()
	return event
}
func (c *Controller) Reset() bool {
	c.mu.RLock()
	probe := c.probe
	c.mu.RUnlock()
	if probe != nil {
		probe()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// Re-check active alarms under the write lock immediately before clearing
	// the latch. The safety check and the latch clear must be atomic: a new
	// overload surfaced by the probe or a concurrent Trigger landing in the
	// window above would otherwise be missed, leaving the controller armed
	// with an active alarm in the list.
	if c.hasActiveLocked() {
		return false
	}
	c.latched = false
	c.armed = true
	return true
}
func (c *Controller) hasActiveLocked() bool {
	for _, alarm := range c.alarms {
		if alarm.Active {
			return true
		}
	}
	return false
}
func (c *Controller) Active() []Alarm {
	c.mu.RLock()
	out := make([]Alarm, 0, len(c.alarms))
	for _, alarm := range c.alarms {
		if alarm.Active {
			out = append(out, alarm)
		}
	}
	c.mu.RUnlock()
	return out
}
func (c *Controller) Armed() bool { c.mu.RLock(); value := c.armed; c.mu.RUnlock(); return value }
func (c *Controller) Clear(id string) error {
	c.mu.Lock()
	alarm, ok := c.alarms[id]
	if !ok {
		c.mu.Unlock()
		return fmt.Errorf("alarm not found")
	}
	alarm.Active = false
	c.alarms[id] = alarm
	c.mu.Unlock()
	return nil
}
