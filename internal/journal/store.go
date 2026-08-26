package journal

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"
)

type Store struct {
	mu     sync.RWMutex
	path   string
	events []Event
}

func NewStore(path string) *Store { return &Store{path: path, events: make([]Event, 0, 64)} }

func (s *Store) Append(event Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	if s.path == "" {
		return nil
	}
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(event)
}

func (s *Store) List() []Event {
	s.mu.RLock()
	out := append([]Event(nil), s.events...)
	s.mu.RUnlock()
	return out
}

func (s *Store) Count(kind string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, event := range s.events {
		if kind == "" || event.Kind == kind {
			n++
		}
	}
	return n
}

func (s *Store) Load() error {
	if s.path == "" {
		return nil
	}
	file, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		s.events = append(s.events, event)
	}
	return scanner.Err()
}
