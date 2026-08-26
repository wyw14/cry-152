package model

import (
	"github.com/google/uuid"
	"time"
)

type SessionState string

const (
	StateRehearsing SessionState = "rehearsing"
	StateArmed      SessionState = "armed"
	StateRunning    SessionState = "running"
	StateHeld       SessionState = "held"
	StateStopping   SessionState = "stopping"
	StateClosed     SessionState = "closed"
)

type Motion struct {
	DeviceID string
	Target   float64
	Speed    float64
	Duration time.Duration
}

type Cue struct {
	ID              uuid.UUID
	Name            string
	Motions         []Motion
	CurtainPosition float64
	Generation      int
}

type Scene struct {
	ID         uuid.UUID
	Name       string
	Cues       []Cue
	Generation int
}

type Session struct {
	ID         uuid.UUID
	SceneID    uuid.UUID
	Generation int
	State      SessionState
	StartedAt  time.Time
	UpdatedAt  time.Time
}

type Command struct {
	ID         uuid.UUID
	DeviceID   string
	Target     float64
	Speed      float64
	SessionID  uuid.UUID
	Generation int
}

type SafetyEvent struct {
	ID        uuid.UUID
	Kind      string
	DeviceID  string
	Value     float64
	SessionID uuid.UUID
	At        time.Time
}

type Snapshot struct {
	Session   Session
	Scene     Scene
	Positions map[string]float64
	Alarms    []SafetyEvent
	Revision  uuid.UUID
}

func NewMotion(device string, target, speed float64) Motion {
	return Motion{DeviceID: device, Target: target, Speed: speed, Duration: time.Millisecond * 20}
}

func NewCue(name string, generation int, motions ...Motion) Cue {
	return Cue{ID: uuid.New(), Name: name, Motions: append([]Motion(nil), motions...), Generation: generation}
}

func NewScene(name string, generation int, cues ...Cue) Scene {
	return Scene{ID: uuid.New(), Name: name, Cues: append([]Cue(nil), cues...), Generation: generation}
}
