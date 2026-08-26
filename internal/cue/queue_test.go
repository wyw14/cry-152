package cue

import (
	"context"
	"testing"

	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
)

// newQueueForTest builds a Queue with a single registered cue, mirroring how
// Runtime wires one up in service.NewRuntime.
func newQueueForTest(t *testing.T) (*Queue, model.Cue) {
	t.Helper()
	store := journal.NewStore(t.Name() + "-events.jsonl")
	q := NewQueue(store)
	cue := model.NewCue("lift", 1, model.NewMotion("hoist-1", 4, 2))
	if err := q.Add(cue); err != nil {
		t.Fatalf("Add: %v", err)
	}
	return q, cue
}

// Regression: Hold(id) must cancel only the in-flight cue's context and leave
// the long-lived sharedCtx root intact. Before the fix, Hold called
// sharedCancel() directly, which killed the hoist/lift feedback readers; a
// later Resume then derived a born-canceled context and the UI stayed stuck
// on "moving" while the device kept moving.
func TestQueueHoldPreservesFeedbackRoot(t *testing.T) {
	q, cue := newQueueForTest(t)
	defer q.Close()

	id := cue.ID.String()

	// Acquire the cue's execution context, then hold it.
	ctx := q.Context(id)
	select {
	case <-ctx.Done():
		t.Fatalf("context for %s is born-canceled before Hold", id)
	default:
	}
	q.Hold(id)

	// The held cue's context must now be done.
	select {
	case <-ctx.Done():
	default:
		t.Fatalf("Hold did not cancel the in-flight cue context for %s", id)
	}

	// The shared feedback root must still be alive — this is the crux of the
	// bug: the hoist/lift feedback readers back onto sharedCtx and must
	// survive a Hold/Resume cycle.
	if !q.FeedbackAlive() {
		t.Fatalf("FeedbackAlive() = false after Hold; shared root was canceled")
	}
}

// Regression: Resume(id) after Hold(id) must return a fresh, non-canceled
// context. With the old sharedCancel()-based Hold, Resume derived from an
// already-canceled root and handed back a born-canceled context.
func TestQueueResumeAfterHoldYieldsFreshContext(t *testing.T) {
	q, cue := newQueueForTest(t)
	defer q.Close()

	id := cue.ID.String()

	// Hold then resume: the resumed context must not be done.
	q.Hold(id)
	resumed := q.Resume(id)
	select {
	case <-resumed.Done():
		t.Fatalf("Resume returned an already-canceled context for %s", id)
	default:
	}

	// And the feedback root must still report alive.
	if !q.FeedbackAlive() {
		t.Fatalf("FeedbackAlive() = false after Resume; shared root was canceled")
	}

	// Re-holding the resumed context should cancel exactly it.
	q.Hold(id)
	select {
	case <-resumed.Done():
	default:
		t.Fatalf("second Hold did not cancel the resumed context for %s", id)
	}
	if !q.FeedbackAlive() {
		t.Fatalf("FeedbackAlive() = false after second Hold; shared root was canceled")
	}
}

// Context(id) called twice without an intervening Hold must hand back a
// fresh child each time and must not accumulate dead cancel funcs in the map.
func TestQueueContextReplacesPriorEntry(t *testing.T) {
	q, cue := newQueueForTest(t)
	defer q.Close()

	id := cue.ID.String()

	first := q.Context(id)
	second := q.Context(id)
	if first == second {
		t.Fatalf("Context(%s) returned the same context twice", id)
	}
	// Replacing the entry must cancel the prior context so it cannot leak.
	select {
	case <-first.Done():
	default:
		t.Fatalf("prior context for %s was not canceled when superseded", id)
	}
	// The latest context stays live until explicitly held.
	select {
	case <-second.Done():
		t.Fatalf("latest context for %s is done before Hold", id)
	default:
	}
	if !q.FeedbackAlive() {
		t.Fatalf("FeedbackAlive() = false; shared root was canceled")
	}
}

// Close is the sole legitimate path that tears down sharedCtx.
func TestQueueCloseCancelsFeedbackRoot(t *testing.T) {
	q, cue := newQueueForTest(t)
	id := cue.ID.String()

	ctx := q.Context(id)
	q.Close()

	if q.FeedbackAlive() {
		t.Fatalf("FeedbackAlive() = true after Close; shared root not canceled")
	}
	select {
	case <-ctx.Done():
	default:
		t.Fatalf("cue context for %s not canceled by Close", id)
	}
}

// Ensure the shared root is independent of the per-cue cancel tree: a cue
// context canceled via Hold must not drag down an unrelated background ctx.
func TestQueueHoldIsolatedFromBackground(t *testing.T) {
	q, cue := newQueueForTest(t)
	defer q.Close()

	id := cue.ID.String()
	bg, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = q.Context(id)
	q.Hold(id)

	select {
	case <-bg.Done():
		t.Fatalf("unrelated background context was canceled by Hold(%s)", id)
	default:
	}
}
