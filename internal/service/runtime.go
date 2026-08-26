package service

import (
	"context"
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
	"time"
)

func NewRuntime(path string) *Runtime {
	store := journal.NewStore(path)
	guard := zone.NewGuard()
	scene := model.NewScene("opening", 1, model.NewCue("lift", 1, model.NewMotion("hoist-1", 4, 2), model.NewMotion("lift-1", 2, 1)))
	_ = model.ValidateCue(scene.Cues[0])
	showCoord := show.NewCoordinator(scene, guard, store)
	q := cue.NewQueue(store)
	_ = q.Recover(scene)
	hd := hoist.NewDevice("hoist-1")
	he := hoist.NewExecutor(hd)
	ld := lift.NewDevice("lift-1")
	le := lift.NewExecutor(ld)
	bc := brake.NewCoordinator()
	planner := motion.NewPlanner(he, le, store, bc)
	cd := curtain.NewController(curtain.Optional(true))
	sensor := load.NewSensor("load-1", time.Millisecond)
	receiver := load.NewReceiver(sensor)
	ec := estop.NewController()
	return &Runtime{Journal: store, Guard: guard, Show: showCoord, Queue: q, Curtain: cd, Planner: planner, Hoist: he, Lift: le, Loads: receiver, Brake: bc, Estop: ec, Policy: estop.NewPolicy(ec), Scene: scene}
}

func (r *Runtime) StartShow() error {
	r.Show.Begin()
	if err := r.Show.Arm(); err != nil {
		return err
	}
	r.Curtain.StartSession(context.Background(), r.Show.Session())
	return r.Show.Start()
}
func (r *Runtime) DispatchCue(ctx context.Context) <-chan motion.Result {
	session := r.Show.Session()
	cue := r.Scene.Cues[0]
	return r.Planner.ExecuteCue(ctx, session, cue)
}
func (r *Runtime) ReceiveLoad() (load.Reading, error) { return r.Loads.Ingest() }
func (r *Runtime) TriggerEstop(kind string, value float64) model.SafetyEvent {
	return r.Estop.Trigger(kind, "hoist-1", value)
}
