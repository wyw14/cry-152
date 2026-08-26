package curtain

import (
	"context"
	"github.com/wyw14/cry-152/internal/model"
	"time"
)

func (c *Controller) Query(ctx context.Context) (float64, error) {
	c.mu.RLock()
	driver := c.driver
	c.sessionCtx = ctx
	session := c.sessionCtx
	fallback := c.position
	c.mu.RUnlock()
	if driver == nil {
		return fallback, nil
	}
	if session == nil {
		session = context.Background()
	}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-time.After(time.Millisecond):
	}
	return driver.Position(), nil
}

func (c *Controller) SessionActive() bool {
	c.mu.RLock()
	session := c.sessionCtx
	c.mu.RUnlock()
	if session == nil {
		return false
	}
	select {
	case <-session.Done():
		return false
	default:
		return true
	}
}

func (c *Controller) Snapshot() model.Snapshot {
	c.mu.RLock()
	position := c.position
	session := c.session
	c.mu.RUnlock()
	return model.Snapshot{Session: session, Positions: map[string]float64{"curtain": position}}
}
