package model

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"time"
)

func ValidateMotion(m Motion) error {
	if m.DeviceID == "" {
		return errors.New("device id is required")
	}
	if m.Speed <= 0 {
		return fmt.Errorf("speed must be positive for %s", m.DeviceID)
	}
	if m.Duration <= 0 {
		return fmt.Errorf("duration must be positive for %s", m.DeviceID)
	}
	return nil
}

func ValidateCue(c Cue) error {
	if c.ID == uuid.Nil {
		return errors.New("cue id is required")
	}
	if c.Name == "" {
		return errors.New("cue name is required")
	}
	if len(c.Motions) == 0 {
		return errors.New("cue needs at least one motion")
	}
	for _, motion := range c.Motions {
		if err := ValidateMotion(motion); err != nil {
			return err
		}
	}
	return nil
}

func CloneMotions(in []Motion) []Motion {
	out := make([]Motion, len(in))
	copy(out, in)
	return out
}

func NewSession(scene Scene) Session {
	now := time.Now().UTC()
	return Session{ID: uuid.New(), SceneID: scene.ID, Generation: scene.Generation, State: StateRehearsing, StartedAt: now, UpdatedAt: now}
}

func (s *Session) Advance(next SessionState) error {
	valid := map[SessionState]map[SessionState]bool{
		StateRehearsing: {StateArmed: true, StateClosed: true},
		StateArmed:      {StateRunning: true, StateHeld: true, StateStopping: true},
		StateRunning:    {StateHeld: true, StateStopping: true},
		StateHeld:       {StateRunning: true, StateStopping: true},
		StateStopping:   {StateClosed: true},
		StateClosed:     {},
	}
	if !valid[s.State][next] {
		return fmt.Errorf("invalid transition %s to %s", s.State, next)
	}
	s.State = next
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (s Session) Snapshot() Session { return s }

func (s Scene) Cue(id uuid.UUID) (Cue, bool) {
	for _, cue := range s.Cues {
		if cue.ID == id {
			return cue, true
		}
	}
	return Cue{}, false
}
