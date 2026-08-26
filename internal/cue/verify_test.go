package cue

import (
    "encoding/json"
    "strings"
    "testing"
    "github.com/wyw14/cry-152/internal/model"
)

func TestCueLoaderReportsOversizedSceneWithoutPartialPublish(t *testing.T) {
    cue := model.NewCue(strings.Repeat("x", 4096), 1, model.NewMotion("h1", 1, 1))
    data, err := json.Marshal(cue)
    if err != nil { t.Fatal(err) }
    loaded, err := (Loader{MaxBytes: 128}).Load(append(data, '\n'))
    if err == nil { t.Fatal("oversized scene was accepted") }
    if len(loaded) != 0 { t.Fatalf("partial cues=%d", len(loaded)) }
}
