package motion

import (
	"context"
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/brake"
	"github.com/wyw14/cry-152/internal/hoist"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/lift"
	"github.com/wyw14/cry-152/internal/model"
)

func NewPlanner(h *hoist.Executor, l *lift.Executor, j *journal.Store, b *brake.Coordinator) *Planner {
	return &Planner{hoist: h, lift: l, journal: j, brakes: b, barrier: NewBarrier()}
}

func (p *Planner) acquire(command model.Command) *model.Command {
	p.pool.mu.Lock()
	var out *model.Command
	n := len(p.pool.free)
	if n > 0 {
		out = p.pool.free[n-1]
		p.pool.free = p.pool.free[:n-1]
	} else {
		out = &model.Command{}
	}
	*out = command
	p.pool.mu.Unlock()
	return out
}
func (p *Planner) release(command *model.Command) {
	p.pool.mu.Lock()
	p.pool.free = append(p.pool.free, command)
	p.pool.mu.Unlock()
}

func (p *Planner) Dispatch(ctx context.Context, session model.Session, motion model.Motion) <-chan error {
	command := p.acquire(model.Command{ID: uuid.New(), DeviceID: motion.DeviceID, Target: motion.Target, Speed: motion.Speed, SessionID: session.ID, Generation: session.Generation})
	done := make(chan error, 1)
	go func(inFlight *model.Command) {
		err := p.hoist.Execute(inFlight)
		if err == nil {
			err = p.journal.AuditMotion(*inFlight)
		}
		p.release(inFlight)
		done <- err
	}(command)
	return done
}

func (p *Planner) ExecuteCue(ctx context.Context, session model.Session, cue model.Cue) <-chan Result {
	p.barrierMu.Lock()
	barrier := p.barrier
	// The completion barrier is per-cue: each cue must release its own fresh
	// barrier. A barrier left over from a previous cue has already had its
	// done channel closed (by Release) and, because sync.Once makes Release a
	// no-op on reuse, would also defeat the next wait. Replace any closed or
	// nil barrier with a fresh one so the next scene cannot reuse the
	// previous cue's already-completed barrier — which previously made the
	// barrier wait return instantly (duration 0) and let downstream devices
	// (e.g. batten hoists) start before the lift was in position.
	if barrier == nil || barrier.Closed() {
		barrier = NewBarrier()
		p.barrier = barrier
	}
	p.barrierMu.Unlock()
	result := make(chan Result, 1)
	go func() {
		count := 0
		for _, motion := range cue.Motions {
			select {
			case <-ctx.Done():
				result <- Result{CueID: cue.ID.String(), Commands: count, Error: ctx.Err()}
				return
			default:
			}
			done := p.Dispatch(ctx, session, motion)
			if err := <-done; err != nil {
				result <- Result{CueID: cue.ID.String(), Commands: count, Error: err}
				return
			}
			count++
		}
		barrier.Release()
		result <- Result{CueID: cue.ID.String(), Commands: count}
	}()
	return result
}

func (p *Planner) CurrentBarrier() *Barrier {
	p.barrierMu.Lock()
	b := p.barrier
	p.barrierMu.Unlock()
	return b
}
