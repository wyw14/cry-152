package journal

import (
	"sort"
	"time"
)

type Query struct {
	Kind   string
	Device string
	Since  time.Time
	Limit  int
}

func (s *Store) Query(q Query) []Event {
	events := s.List()
	filtered := make([]Event, 0, len(events))
	for _, event := range events {
		if q.Kind != "" && event.Kind != q.Kind {
			continue
		}
		if q.Device != "" && event.DeviceID != q.Device {
			continue
		}
		if !q.Since.IsZero() && event.At.Before(q.Since) {
			continue
		}
		filtered = append(filtered, event)
	}
	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].At.Before(filtered[j].At) })
	if q.Limit > 0 && len(filtered) > q.Limit {
		filtered = filtered[len(filtered)-q.Limit:]
	}
	return filtered
}
func (s *Store) Devices() []string {
	events := s.List()
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, event := range events {
		if event.DeviceID != "" && !seen[event.DeviceID] {
			seen[event.DeviceID] = true
			out = append(out, event.DeviceID)
		}
	}
	sort.Strings(out)
	return out
}
func (s *Store) Kinds() []string {
	events := s.List()
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, event := range events {
		if !seen[event.Kind] {
			seen[event.Kind] = true
			out = append(out, event.Kind)
		}
	}
	sort.Strings(out)
	return out
}
func (s *Store) Window(start, end time.Time) []Event {
	return s.Query(Query{Since: start, Limit: 0})[:s.limitEnd(end)]
}
func (s *Store) limitEnd(end time.Time) int {
	events := s.List()
	n := 0
	for _, event := range events {
		if end.IsZero() || !event.At.After(end) {
			n++
		}
	}
	if n > len(events) {
		return len(events)
	}
	return n
}
func (s *Store) LastMessage() string {
	event, ok := s.Latest("")
	if !ok {
		return ""
	}
	return event.Message
}
func (s *Store) HasSafety() bool { return s.Count("safety") > 0 }
func (s *Store) Digest() int     { return len(s.List())*31 + len(s.Devices())*7 + len(s.Kinds()) }
