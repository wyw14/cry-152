package api

import (
    "context"
    "testing"
    "github.com/wyw14/cry-152/internal/curtain"
    "github.com/wyw14/cry-152/internal/model"
)

func TestStatusTimeoutCannotCancelCurtainDeviceSession(t *testing.T) {
    controller := curtain.NewController(curtain.NewMotorDriver("c1"))
    controller.StartSession(context.Background(), model.NewSession(model.NewScene("s", 1, model.NewCue("c", 1, model.NewMotion("h1", 1, 1)))))
    ctx, cancel := context.WithCancel(context.Background())
    cancel()
    _, _ = controller.Query(ctx)
    if !controller.SessionActive() { t.Fatal("request timeout canceled device session") }
}
