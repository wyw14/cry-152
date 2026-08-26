package journal

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/model"
)

func (s *Store) AuditMotion(command model.Command) error {
	return s.Append(MotionEvent(command, "motion accepted"))
}

func (s *Store) AuditSafety(kind string, session uuid.UUID, device string, value float64) error {
	return s.Append(SafetyEvent(kind, session, device, value))
}

func (s *Store) Recover() (int, error) {
	if err := s.Load(); err != nil {
		return 0, err
	}
	return len(s.List()), nil
}

func (s *Store) Latest(kind string) (Event, bool) {
	events := s.List()
	for i := len(events) - 1; i >= 0; i-- {
		if kind == "" || events[i].Kind == kind {
			return events[i], true
		}
	}
	return Event{}, false
}
