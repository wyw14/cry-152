package motion

import (
	"context"
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/brake"
	"github.com/wyw14/cry-152/internal/model"
)

func (p *Planner) Plan(ctx context.Context, session model.Session, cue model.Cue) ([]model.Command, error) {
	if err := model.ValidateCue(cue); err != nil {
		return nil, err
	}
	out := make([]model.Command, 0, len(cue.Motions))
	for _, m := range cue.Motions {
		out = append(out, model.Command{ID: uuid.New(), DeviceID: m.DeviceID, Target: m.Target, Speed: m.Speed, SessionID: session.ID, Generation: session.Generation})
	}
	return out, nil
}

func (p *Planner) SafetyProof(proof brake.Proof) bool {
	return proof.SessionID != uuid.Nil && proof.Ready
}

func (p *Planner) ResetBarrier() { p.barrierMu.Lock(); p.barrier = NewBarrier(); p.barrierMu.Unlock() }
