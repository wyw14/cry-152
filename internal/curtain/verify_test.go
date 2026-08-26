package curtain

import (
    "context"
    "testing"
)

func TestCueWithoutCurtainDoesNotArmTypedNilDriver(t *testing.T) {
    controller := NewController(Optional(false))
    if err := controller.Arm(context.Background()); err != nil { t.Fatal(err) }
}
