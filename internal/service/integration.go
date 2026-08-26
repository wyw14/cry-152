package service

import "github.com/wyw14/cry-152/internal/model"

func (r *Runtime) AcceptCue(cue model.Cue) error {
	r.Scene.Cues = append(r.Scene.Cues, cue)
	return r.Queue.Add(cue)
}
func (r *Runtime) SafetyReady() bool { return r.Estop.Armed() && len(r.Guard.Active()) == 0 }
func (r *Runtime) Revision() int     { return r.Show.Generation() }
