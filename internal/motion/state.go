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

// Done returns a channel that is closed once the barrier is released.
func (b *Barrier) Done() <-chan struct{} { return b.done }

// Closed reports whether the barrier has already been released. It is a
// non-blocking snapshot: callers use it to decide whether the current
// completion barrier is stale and must be replaced with a fresh one.
func (b *Barrier) Closed() bool {
	select {
	case <-b.done:
		return true
	default:
		return false
	}
}
