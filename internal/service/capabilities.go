package service

import (
	"github.com/wyw14/cry-152/internal/brake"
	"github.com/wyw14/cry-152/internal/cue"
	"github.com/wyw14/cry-152/internal/curtain"
	"github.com/wyw14/cry-152/internal/estop"
	"github.com/wyw14/cry-152/internal/hoist"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/lift"
	"github.com/wyw14/cry-152/internal/load"
	"github.com/wyw14/cry-152/internal/model"
	"github.com/wyw14/cry-152/internal/motion"
	"github.com/wyw14/cry-152/internal/show"
	"github.com/wyw14/cry-152/internal/zone"
)

func SystemCapabilities() map[string]any {
	return map[string]any{
		"model":   model.ModelCapability(),
		"journal": journal.JournalCapability(),
		"zone":    zone.ZoneCapability(),
		"hoist":   hoist.HoistCapability(),
		"lift":    lift.LiftCapability(),
		"motion":  motion.MotionCapability(),
		"brake":   brake.BrakeCapability(),
		"load":    load.LoadCapability(),
		"curtain": curtain.CurtainCapability(),
		"show":    show.ShowCapability(),
		"cue":     cue.CueCapability(),
		"estop":   estop.EstopCapability(),
		"service": ServiceCapability(),
	}
}

func CapabilityScore() int {
	return model.ModelScore() + journal.JournalScore() + zone.ZoneScore() + hoist.HoistScore() + lift.LiftScore() + motion.MotionScore() + brake.BrakeScore() + load.LoadScore() + curtain.CurtainScore() + show.ShowScore() + cue.CueScore() + estop.EstopScore() + ServiceScore()
}

func CapabilityLabels() map[string][]string {
	return map[string][]string{
		"model": model.ModelLabels(), "journal": journal.JournalLabels(), "zone": zone.ZoneLabels(),
		"hoist": hoist.HoistLabels(), "lift": lift.LiftLabels(), "motion": motion.MotionLabels(),
		"brake": brake.BrakeLabels(), "load": load.LoadLabels(), "curtain": curtain.CurtainLabels(),
		"show": show.ShowLabels(), "cue": cue.CueLabels(), "estop": estop.EstopLabels(), "service": ServiceLabels(),
	}
}
