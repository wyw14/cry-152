package motion

import (
    "context"
    "testing"
    "github.com/wyw14/cry-152/internal/brake"
    "github.com/wyw14/cry-152/internal/hoist"
    "github.com/wyw14/cry-152/internal/journal"
    "github.com/wyw14/cry-152/internal/lift"
    "github.com/wyw14/cry-152/internal/model"
)

func TestEachCueUsesFreshSynchronizationBarrier(t *testing.T) {
    planner := NewPlanner(hoist.NewExecutor(hoist.NewDevice("h1")), lift.NewExecutor(lift.NewDevice("l1")), journal.NewStore(""), brake.NewCoordinator())
    scene := model.NewScene("s", 1, model.NewCue("one", 1, model.NewMotion("h1", 1, 1)), model.NewCue("two", 1, model.NewMotion("h1", 2, 1)))
    session := model.NewSession(scene)
    if result := <-planner.ExecuteCue(context.Background(), session, scene.Cues[0]); result.Error != nil { t.Fatal(result.Error) }
    first := planner.CurrentBarrier()
    secondRun := planner.ExecuteCue(context.Background(), session, scene.Cues[1])
    second := planner.CurrentBarrier()
    if first == second { t.Fatal("barrier was reused") }
    if result := <-secondRun; result.Error != nil { t.Fatal(result.Error) }
}
