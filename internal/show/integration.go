package show

import "github.com/wyw14/cry-152/internal/model"

func (c *Coordinator) OperationalState() map[string]any {
	session := c.Session()
	return map[string]any{
		"session_id":  session.ID.String(),
		"state":       session.State,
		"generation":  session.Generation,
		"running":     session.State == model.StateRunning,
		"zones_clear": len(c.guard.Active()) == 0,
	}
}
