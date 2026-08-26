package estop

import "testing"

func TestEstopResetCannotRaceWithNewSafetyAlarm(t *testing.T) {
    controller := NewController()
    controller.SetResetProbe(func(){ controller.Trigger("overload", "h1", 150) })
    if controller.Reset() { t.Fatal("reset cleared a concurrently arriving alarm") }
    if controller.Armed() { t.Fatal("cue was rearmed with active alarm") }
    if len(controller.Active()) != 1 { t.Fatal("new alarm was lost") }
}
