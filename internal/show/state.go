package show

import (
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
	"github.com/wyw14/cry-152/internal/zone"
	"sync"
)

type Coordinator struct {
	mu      sync.RWMutex
	scene   model.Scene
	session model.Session
	guard   *zone.Guard
	journal *journal.Store
}
