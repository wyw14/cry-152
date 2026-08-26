package hoist

import "github.com/wyw14/cry-152/internal/model"

func (e *Executor) CommandFor(m model.Motion, session model.Session) model.Command {
	return model.Command{ID: modelCommandID(), DeviceID: m.DeviceID, Target: m.Target, Speed: m.Speed, SessionID: session.ID, Generation: session.Generation}
}

func modelCommandID() [16]byte {
	return [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
}

func (e *Executor) Healthy() bool { return e.device != nil && e.device.ID != "" }
