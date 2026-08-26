package curtain

import (
	"context"
	"fmt"
	"github.com/wyw14/cry-152/internal/model"
)

func NewMotorDriver(id string) *MotorDriver   { return &MotorDriver{id: id} }
func NewController(driver Driver) *Controller { return &Controller{driver: driver} }

func Optional(enabled bool) Driver {
	if !enabled {
		var driver *MotorDriver
		return driver
	}
	return NewMotorDriver("curtain-main")
}

func (m *MotorDriver) Arm(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	m.mu.Lock()
	m.armed = true
	m.mu.Unlock()
	return nil
}
func (m *MotorDriver) Move(ctx context.Context, position float64) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	m.mu.Lock()
	if !m.armed {
		m.mu.Unlock()
		return fmt.Errorf("driver not armed")
	}
	m.position = position
	m.mu.Unlock()
	return nil
}
func (m *MotorDriver) Position() float64 {
	m.mu.RLock()
	value := m.position
	m.mu.RUnlock()
	return value
}

func (c *Controller) Arm(ctx context.Context) error {
	c.mu.RLock()
	driver := c.driver
	c.mu.RUnlock()
	if driver == nil {
		return nil
	}
	return driver.Arm(ctx)
}
func (c *Controller) Move(ctx context.Context, position float64) error {
	c.mu.RLock()
	driver := c.driver
	c.mu.RUnlock()
	if driver == nil {
		return nil
	}
	if err := driver.Move(ctx, position); err != nil {
		return err
	}
	c.mu.Lock()
	c.position = position
	c.mu.Unlock()
	return nil
}

func (c *Controller) StartSession(parent context.Context, session model.Session) {
	c.mu.Lock()
	if c.sessionCancel != nil {
		c.sessionCancel()
	}
	c.sessionCtx, c.sessionCancel = context.WithCancel(parent)
	c.session = session
	c.mu.Unlock()
}

func (c *Controller) StopSession() {
	c.mu.Lock()
	if c.sessionCancel != nil {
		c.sessionCancel()
	}
	c.sessionCancel = nil
	c.mu.Unlock()
}
