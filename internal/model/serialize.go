package model

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
)

type Envelope struct {
	Revision   uuid.UUID `json:"revision"`
	Generation int       `json:"generation"`
	Scene      Scene     `json:"scene"`
}

func NewEnvelope(scene Scene) Envelope {
	return Envelope{Revision: uuid.New(), Generation: scene.Generation, Scene: scene}
}
func (e Envelope) Marshal() ([]byte, error) { return json.Marshal(e) }
func (e Envelope) Validate() error {
	if e.Revision == uuid.Nil {
		return fmt.Errorf("revision missing")
	}
	if len(e.Scene.Cues) == 0 {
		return fmt.Errorf("scene empty")
	}
	if e.Generation != e.Scene.Generation {
		return fmt.Errorf("generation mismatch")
	}
	return nil
}
func ParseEnvelope(data []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return Envelope{}, err
	}
	if err := e.Validate(); err != nil {
		return Envelope{}, err
	}
	return e, nil
}
func (e Envelope) CueIDs() []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(e.Scene.Cues))
	for _, cue := range e.Scene.Cues {
		ids = append(ids, cue.ID)
	}
	return ids
}
func (e Envelope) HasCue(id uuid.UUID) bool {
	for _, candidate := range e.CueIDs() {
		if candidate == id {
			return true
		}
	}
	return false
}
func (e Envelope) MotionCount() int {
	total := 0
	for _, cue := range e.Scene.Cues {
		total += len(cue.Motions)
	}
	return total
}
func (e Envelope) DeviceIDs() []string {
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, cue := range e.Scene.Cues {
		for _, motion := range cue.Motions {
			if !seen[motion.DeviceID] {
				seen[motion.DeviceID] = true
				out = append(out, motion.DeviceID)
			}
		}
	}
	return out
}
func (e Envelope) Summary() map[string]any {
	payload := map[string]any{"revision": e.Revision.String(), "generation": e.Generation, "cues": len(e.Scene.Cues), "motions": e.MotionCount(), "devices": e.DeviceIDs()}
	return payload
}
