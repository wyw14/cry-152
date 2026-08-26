package estop

import (
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
)

func (c *Controller) Audit(store *journal.Store, event model.SafetyEvent) error {
	return store.AuditSafety(event.Kind, event.SessionID, event.DeviceID, event.Value)
}
func (c *Controller) LinkCue(enabled bool) bool { return enabled && c.Armed() }
