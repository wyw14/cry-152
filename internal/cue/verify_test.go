package cue

import (
    "testing"
    "github.com/wyw14/cry-152/internal/journal"
)

func TestCueHoldDoesNotCancelSharedDeviceFeedback(t *testing.T) {
    queue := NewQueue(journal.NewStore(""))
    first := queue.Context("cue-1")
    second := queue.Context("cue-2")
    queue.Hold("cue-1")
    select { case <-first.Done(): default: t.Fatal("held cue context remains active") }
    select { case <-second.Done(): t.Fatal("other cue was canceled"); default: }
    if !queue.FeedbackAlive() { t.Fatal("shared feedback reader was canceled") }
}
