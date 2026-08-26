package cue

import (
	"context"
	"github.com/wyw14/cry-152/internal/curtain"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
	"github.com/wyw14/cry-152/internal/motion"
)

func NewDispatcher(queue *Queue, planner *motion.Planner, controller *curtain.Controller) *Dispatcher {
	return &Dispatcher{queue: queue, planner: planner, curtain: controller}
}

func (d *Dispatcher) Trigger(ctx context.Context, session model.Session, id string) <-chan motion.Result {
	cue, ok := d.queue.Get(id)
	if !ok {
		result := make(chan motion.Result, 1)
		result <- motion.Result{CueID: id, Error: journal.ErrMissingCue{ID: id}}
		return result
	}
	return d.planner.ExecuteCue(ctx, session, cue)
}

func (d *Dispatcher) Arm(ctx context.Context, id string) error {
	_, ok := d.queue.Get(id)
	if !ok {
		return journal.ErrMissingCue{ID: id}
	}
	return d.curtain.Arm(ctx)
}

func (d *Dispatcher) Preview(id string, reverse bool) ([]model.Motion, error) {
	cue, ok := d.queue.Get(id)
	if !ok {
		return nil, journal.ErrMissingCue{ID: id}
	}
	motions := append([]model.Motion(nil), cue.Motions...)
	if reverse {
		for i, j := 0, len(motions)-1; i < j; i, j = i+1, j-1 {
			motions[i], motions[j] = motions[j], motions[i]
		}
	}
	return motions, nil
}
