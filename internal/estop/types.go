package estop

import (
	"github.com/wyw14/cry-152/internal/model"
	"sync"
)

type Alarm struct {
	Event  model.SafetyEvent
	Active bool
}
type Controller struct {
	mu      sync.RWMutex
	alarms  map[string]Alarm
	latched bool
	armed   bool
	probe   func()
}
