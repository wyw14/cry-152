package cue

import (
	"context"
	"github.com/wyw14/cry-152/internal/curtain"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
	"github.com/wyw14/cry-152/internal/motion"
	"sync"
)

type Queue struct {
	mu           sync.RWMutex
	cues         map[string]model.Cue
	sharedCtx    context.Context
	sharedCancel context.CancelFunc
	cueCancels   map[string]context.CancelFunc
	journal      *journal.Store
}
type Loader struct{ MaxBytes int }
type Dispatcher struct {
	queue   *Queue
	planner *motion.Planner
	curtain *curtain.Controller
}
