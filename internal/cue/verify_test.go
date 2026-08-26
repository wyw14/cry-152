package cue

import (
    "testing"
    "github.com/wyw14/cry-152/internal/curtain"
    "github.com/wyw14/cry-152/internal/journal"
    "github.com/wyw14/cry-152/internal/model"
)

func TestReversePreviewCannotReorderLiveCueMotions(t *testing.T) {
    queue := NewQueue(journal.NewStore(""))
    cue := model.NewCue("c", 1, model.NewMotion("first", 1, 1), model.NewMotion("second", 2, 1))
    if err := queue.Add(cue); err != nil { t.Fatal(err) }
    dispatcher := NewDispatcher(queue, nil, curtain.NewController(nil))
    preview, err := dispatcher.Preview(cue.ID.String(), true)
    if err != nil || preview[0].DeviceID != "second" { t.Fatal("reverse preview failed") }
    stored, _ := queue.Get(cue.ID.String())
    if stored.Motions[0].DeviceID != "first" { t.Fatal("live cue was reordered") }
}
