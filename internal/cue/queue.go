package cue

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
	"strings"
)

func NewQueue(store *journal.Store) *Queue {
	ctx, cancel := context.WithCancel(context.Background())
	return &Queue{cues: make(map[string]model.Cue), sharedCtx: ctx, sharedCancel: cancel, cueCancels: make(map[string]context.CancelFunc), journal: store}
}
func (q *Queue) Add(cue model.Cue) error {
	if err := model.ValidateCue(cue); err != nil {
		return err
	}
	q.mu.Lock()
	q.cues[cue.ID.String()] = cue
	q.mu.Unlock()
	return nil
}
func (q *Queue) Get(id string) (model.Cue, bool) {
	q.mu.RLock()
	cue, ok := q.cues[id]
	q.mu.RUnlock()
	return cue, ok
}
// Hold pauses only the in-flight cue identified by id. It must never touch
// sharedCtx: that root backs the long-lived hoist/lift feedback readers, and
// canceling it here would orphan them so that a later Resume produces a
// born-canceled context and the UI stays stuck on "moving" while the device
// keeps moving. Close() is the only thing that tears down sharedCtx.
func (q *Queue) Hold(id string) {
	q.mu.Lock()
	if cancel, ok := q.cueCancels[id]; ok {
		cancel()
		delete(q.cueCancels, id)
	}
	q.mu.Unlock()
}
func (q *Queue) Context(id string) context.Context {
	q.mu.Lock()
	// Drop any prior context for this cue so a Resume after Hold yields a
	// genuinely fresh child of the still-live sharedCtx rather than a stale
	// or already-canceled one.
	if cancel, ok := q.cueCancels[id]; ok {
		cancel()
	}
	ctx, cancel := context.WithCancel(q.sharedCtx)
	q.cueCancels[id] = cancel
	q.mu.Unlock()
	return ctx
}
func (q *Queue) FeedbackAlive() bool {
	select {
	case <-q.sharedCtx.Done():
		return false
	default:
		return true
	}
}

func (l Loader) Load(data []byte) ([]model.Cue, error) {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	scanner.Buffer(make([]byte, 4096), l.MaxBytes)
	out := make([]model.Cue, 0, 8)
	for scanner.Scan() {
		var cue model.Cue
		if err := json.Unmarshal(scanner.Bytes(), &cue); err != nil {
			return nil, err
		}
		out = append(out, cue)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scene stream: %w", err)
	}
	return out, nil
}
