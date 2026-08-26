package curtain

import (
	"context"
	"github.com/wyw14/cry-152/internal/model"
	"sync"
)

type Driver interface {
	Arm(context.Context) error
	Move(context.Context, float64) error
	Position() float64
}
type MotorDriver struct {
	mu       sync.RWMutex
	id       string
	position float64
	armed    bool
}
type Controller struct {
	mu            sync.RWMutex
	driver        Driver
	sessionCtx    context.Context
	sessionCancel context.CancelFunc
	position      float64
	session       model.Session
}
