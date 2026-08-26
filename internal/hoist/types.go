package hoist

import (
	"errors"
	"github.com/wyw14/cry-152/internal/model"
	"sync"
	"time"
)

var ErrOverload = errors.New("hoist overload")

type Device struct {
	ID       string
	mu       sync.RWMutex
	records  []model.Command
	waits    map[string]chan struct{}
	failures map[string]error
	delay    time.Duration
}

type Executor struct{ device *Device }
