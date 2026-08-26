package motion

import (
    "context"
    "testing"
    "time"
    "github.com/wyw14/cry-152/internal/brake"
    "github.com/wyw14/cry-152/internal/hoist"
    "github.com/wyw14/cry-152/internal/journal"
    "github.com/wyw14/cry-152/internal/lift"
    "github.com/wyw14/cry-152/internal/model"
)

func TestPooledMotionCommandRemainsStableUntilHoistAck(t *testing.T) {
    device := hoist.NewDevice("h1")
    executor := hoist.NewExecutor(device)
    executor.SetDelay(50*time.Millisecond)
    planner := NewPlanner(executor, lift.NewExecutor(lift.NewDevice("l1")), journal.NewStore(""), brake.NewCoordinator())
    session := model.NewSession(model.NewScene("s", 1, model.NewCue("c", 1, model.NewMotion("h1", 1, 1))))
    first := planner.Dispatch(context.Background(), session, model.NewMotion("h1", 10, 1))
    deadline := time.Now().Add(time.Second)
    var id string
    for time.Now().Before(deadline) { records := executor.Records(); if len(records) > 0 { id = records[0].ID.String(); break }; time.Sleep(time.Millisecond) }
    if id == "" { t.Fatal("first command was not accepted") }
    second := planner.Dispatch(context.Background(), session, model.NewMotion("h1", 20, 2))
    if err := <-first; err != nil { t.Fatal(err) }
    if err := <-second; err != nil { t.Fatal(err) }
    events := planner.journal.List()
    if len(events) != 2 { t.Fatalf("events=%d", len(events)) }
    stable := false
    for _, event := range events { target, _ := event.Payload["target"].(float64); if target == 10 { stable = true } }
    if !stable { t.Fatal("first target changed before acknowledgement") }
}
