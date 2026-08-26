package show

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/model"
)

func (c *Coordinator) Snapshot() model.Snapshot {
	c.mu.RLock()
	session := c.session
	scene := c.scene
	c.mu.RUnlock()
	return model.Snapshot{Session: session, Scene: scene, Positions: map[string]float64{}, Revision: uuid.New()}
}
func (c *Coordinator) Generation() int {
	c.mu.RLock()
	value := c.session.Generation
	c.mu.RUnlock()
	return value
}
func (c *Coordinator) AcceptGeneration(generation int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation != c.scene.Generation {
		return false
	}
	c.session.Generation = generation
	return true
}
