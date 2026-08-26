package cue

import (
	"bufio"
	"context"
	"encoding/json"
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
func (q *Queue) Hold(id string) {
	q.mu.Lock()
	if cancel := q.cueCancels[id]; cancel != nil {
		cancel()
	}
	q.mu.Unlock()
}
func (q *Queue) Context(id string) context.Context {
	q.mu.Lock()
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
	// When a cue line exceeds the buffer capacity (l.MaxBytes) the scanner
	// stops early with bufio.ErrTooLong. Surface that error and discard the
	// partial result so the half-queue is never published as if complete.
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
