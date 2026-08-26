package cue

import (
	"github.com/wyw14/cry-152/internal/model"
	"sort"
)

func (q *Queue) Cues() []model.Cue {
	q.mu.RLock()
	out := make([]model.Cue, 0, len(q.cues))
	for _, item := range q.cues {
		out = append(out, item)
	}
	q.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (q *Queue) Summary() map[string]any {
	items := q.Cues()
	motions := 0
	for _, item := range items {
		motions += len(item.Motions)
	}
	return map[string]any{"cues": len(items), "motions": motions, "feedback_alive": q.FeedbackAlive()}
}
