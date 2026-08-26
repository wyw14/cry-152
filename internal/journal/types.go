package journal

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/model"
	"time"
)

type Event struct {
	ID        uuid.UUID      `json:"id"`
	Kind      string         `json:"kind"`
	Message   string         `json:"message"`
	SessionID uuid.UUID      `json:"session_id"`
	DeviceID  string         `json:"device_id,omitempty"`
	At        time.Time      `json:"at"`
	Payload   map[string]any `json:"payload,omitempty"`
}

func MotionEvent(command model.Command, message string) Event {
	return Event{ID: uuid.New(), Kind: "motion", Message: message, SessionID: command.SessionID, DeviceID: command.DeviceID, At: time.Now().UTC(), Payload: map[string]any{"target": command.Target, "speed": command.Speed}}
}

func SafetyEvent(kind string, session uuid.UUID, device string, value float64) Event {
	return Event{ID: uuid.New(), Kind: kind, Message: kind, SessionID: session, DeviceID: device, At: time.Now().UTC(), Payload: map[string]any{"value": value}}
}
