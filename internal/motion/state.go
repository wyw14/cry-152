package motion

import (
	"github.com/wyw14/cry-152/internal/brake"
	"github.com/wyw14/cry-152/internal/hoist"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/lift"
	"github.com/wyw14/cry-152/internal/model"
	"sync"
)

type commandPool struct {
	mu   sync.Mutex
	free []*model.Command
}
type Barrier struct {
	done chan struct{}
	once sync.Once
}
type Planner struct {
	hoist     *hoist.Executor
	lift      *lift.Executor
	journal   *journal.Store
	brakes    *brake.Coordinator
	pool      commandPool
	barrierMu sync.Mutex
	barrier   *Barrier
}
type Result struct {
	CueID    string
	Commands int
	Error    error
}

func NewBarrier() *Barrier  { return &Barrier{done: make(chan struct{})} }
func (b *Barrier) Release() { b.once.Do(func() { close(b.done) }) }
func (b *Barrier) Wait()    { <-b.done }
