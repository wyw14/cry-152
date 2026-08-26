package brake

import (
    "testing"
    "time"
    "github.com/google/uuid"
)

func TestBrakeProofBroadcastReachesEveryRequiredConsumer(t *testing.T) {
    coordinator := NewCoordinator()
    planner := coordinator.Subscribe("planner")
    audit := coordinator.Subscribe("audit")
    expected := coordinator.Publish(uuid.New(), "hoist-1", true)
    first, ok := coordinator.Await(planner, 100*time.Millisecond)
    if !ok || first.ID != expected.ID { t.Fatal("planner missed proof") }
    second, ok := coordinator.Await(audit, 100*time.Millisecond)
    if !ok || second.ID != expected.ID { t.Fatal("audit missed proof") }
}
