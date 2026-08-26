package cue

import (
	"context"
	"github.com/wyw14/cry-152/internal/model"
)

func (q *Queue) Recover(scene model.Scene) error {
	for _, cue := range scene.Cues {
		if err := q.Add(cue); err != nil {
			return err
		}
	}
	return nil
}
func (q *Queue) Resume(id string) context.Context { return q.Context(id) }
func (q *Queue) Close() {
	q.mu.Lock()
	q.sharedCancel()
	q.cueCancels = make(map[string]context.CancelFunc)
	q.mu.Unlock()
}
