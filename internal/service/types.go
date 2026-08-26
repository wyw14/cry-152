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

type Runtime struct {
	Journal *journal.Store
	Guard   *zone.Guard
	Show    *show.Coordinator
	Queue   *cue.Queue
	Curtain *curtain.Controller
	Planner *motion.Planner
	Hoist   *hoist.Executor
	Lift    *lift.Executor
	Loads   *load.Receiver
	Brake   *brake.Coordinator
	Estop   *estop.Controller
	Policy  *estop.Policy
	Scene   model.Scene
}
