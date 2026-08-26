package service

import (
	"context"
	"github.com/wyw14/cry-152/internal/model"
)

func (r *Runtime) Recover() error {
	_, err := r.Journal.Recover()
	if err != nil {
		return err
	}
	return r.Queue.Recover(r.Scene)
}
func (r *Runtime) Status() model.Snapshot {
	snapshot := r.Show.Snapshot()
	snapshot.Positions["hoist-1"] = float64(r.Hoist.PositionCount())
	snapshot.Positions["lift-1"] = r.Lift.Position("lift-1")
	return snapshot
}
func (r *Runtime) Operations() map[string]any {
	envelope := model.NewEnvelope(r.Scene)
	return map[string]any{"state": r.Show.Session().State, "generation": r.Show.Generation(), "cue_count": len(r.Scene.Cues), "scene": envelope.Summary(), "audit": r.AuditDigest(), "queue": r.Queue.Summary(), "show": r.Show.OperationalState()}
}
func (r *Runtime) Equipment() map[string]any {
	return map[string]any{"hoist": r.Hoist.Healthy(), "lift_running": r.Lift.Running(), "curtain_active": r.Curtain.SessionActive(), "capabilities": SystemCapabilities(), "capability_score": CapabilityScore(), "labels": CapabilityLabels()}
}
func (r *Runtime) Interlocks() map[string]any {
	return map[string]any{"zones_clear": len(r.Guard.Active()) == 0, "estop_armed": r.Estop.Armed(), "checks": r.CheckSummary(context.Background())}
}
func (r *Runtime) Incidents() map[string]any {
	return map[string]any{"events": r.Journal.Count("safety"), "alarms": len(r.Estop.Active()), "kinds": r.Journal.Kinds(), "devices": r.Journal.Devices(), "digest": r.Journal.Digest(), "healthy": r.AuditHealthy()}
}
func (r *Runtime) Shutdown(ctx context.Context) error {
	r.Queue.Close()
	r.Curtain.StopSession()
	return r.Show.Close()
}
