package lift

import (
	"context"
	"github.com/wyw14/cry-152/internal/model"
)

func (e *Executor) ExecuteCue(ctx context.Context, motions []model.Motion) error {
	for _, motion := range motions {
		if err := e.Execute(ctx, motion); err != nil {
			return err
		}
	}
	return nil
}

func (e *Executor) Stop() { e.device.mu.Lock(); e.device.running = false; e.device.mu.Unlock() }
