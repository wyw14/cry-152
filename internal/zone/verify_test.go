package zone

import (
    "testing"
    "time"
)

func TestZoneCallbackCanUnsubscribeWithoutPublisherDeadlock(t *testing.T) {
    guard := NewGuard()
    id := 0
    id = guard.Subscribe(func(Occupancy){ guard.Unsubscribe(id) })
    done := make(chan error, 1)
    go func(){ done <- guard.Leave("stage-left") }()
    select { case err := <-done: if err != nil { t.Fatal(err) }; case <-time.After(100*time.Millisecond): t.Fatal("publisher deadlocked") }
}
