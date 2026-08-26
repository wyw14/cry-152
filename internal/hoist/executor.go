package hoist

import (
	"fmt"
	"github.com/wyw14/cry-152/internal/model"
	"time"
)

func NewDevice(id string) *Device {
	return &Device{ID: id, records: make([]model.Command, 0, 16), waits: make(map[string]chan struct{}), failures: make(map[string]error)}
}
func NewExecutor(device *Device) *Executor { return &Executor{device: device} }

func (d *Device) ArmAck(id string) {
	d.mu.Lock()
	if _, ok := d.waits[id]; !ok {
		d.waits[id] = make(chan struct{})
	}
	d.mu.Unlock()
}

func (d *Device) Acknowledge(id string) {
	d.mu.Lock()
	wait := d.waits[id]
	delete(d.waits, id)
	d.mu.Unlock()
	if wait != nil {
		close(wait)
	}
}

func (d *Device) SetFailure(id string, err error) { d.mu.Lock(); d.failures[id] = err; d.mu.Unlock() }

func (d *Device) Execute(command *model.Command) error {
	d.mu.Lock()
	d.records = append(d.records, *command)
	wait := d.waits[command.ID.String()]
	failure := d.failures[command.ID.String()]
	delay := d.delay
	d.mu.Unlock()
	if delay > 0 {
		time.Sleep(delay)
	}
	if wait != nil {
		<-wait
	}
	if failure != nil {
		return fmt.Errorf("device %s: %w", d.ID, failure)
	}
	return nil
}

func (e *Executor) Execute(command *model.Command) error { return e.device.Execute(command) }

func (e *Executor) Records() []model.Command {
	e.device.mu.RLock()
	out := append([]model.Command(nil), e.device.records...)
	e.device.mu.RUnlock()
	return out
}

func (e *Executor) Acknowledge(id string) { e.device.Acknowledge(id) }

func (e *Executor) SetDelay(delay time.Duration) {
	e.device.mu.Lock()
	e.device.delay = delay
	e.device.mu.Unlock()
}
