package show

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
	"github.com/wyw14/cry-152/internal/zone"
)

func NewCoordinator(scene model.Scene, guard *zone.Guard, store *journal.Store) *Coordinator {
	return &Coordinator{scene: scene, guard: guard, journal: store}
}
func (c *Coordinator) Begin() model.Session {
	c.mu.Lock()
	c.guard.OpenSession()
	c.session = model.NewSession(c.scene)
	c.mu.Unlock()
	return c.session
}
func (c *Coordinator) Arm() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.session.Advance(model.StateArmed); err != nil {
		return err
	}
	return c.journal.Append(journal.Event{ID: uuid.New(), Kind: "show", Message: "show armed", SessionID: c.session.ID})
}
func (c *Coordinator) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.session.Advance(model.StateRunning); err != nil {
		return err
	}
	return c.journal.Append(journal.Event{ID: uuid.New(), Kind: "show", Message: "show running", SessionID: c.session.ID})
}
func (c *Coordinator) Hold() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.session.Advance(model.StateHeld)
}
func (c *Coordinator) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.session.Advance(model.StateStopping)
}
func (c *Coordinator) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.session.Advance(model.StateClosed); err != nil {
		return err
	}
	c.guard.CloseSession()
	return nil
}
func (c *Coordinator) Session() model.Session { c.mu.RLock(); s := c.session; c.mu.RUnlock(); return s }
func (c *Coordinator) Scene() model.Scene     { c.mu.RLock(); s := c.scene; c.mu.RUnlock(); return s }
func (c *Coordinator) EnsureRunning() error {
	if c.Session().State != model.StateRunning {
		return fmt.Errorf("show is not running")
	}
	return nil
}
