package load

import (
	"github.com/google/uuid"
	"time"
)

func NewSensor(id string, backoff time.Duration) *Sensor {
	return &Sensor{id: id, backoff: backoff, history: make([]Reading, 0, 32)}
}
func NewReceiver(sensor *Sensor) *Receiver { return &Receiver{sensor: sensor} }
func (s *Sensor) SetReader(reader func() (float64, error)) {
	s.mu.Lock()
	s.reader = reader
	s.mu.Unlock()
}

func (s *Sensor) ReadWithRetry(attempts int) (Reading, error) {
	var last error
	for i := 0; i < attempts; i++ {
		// Only hold the read lock while sampling the reader reference, not
		// across the network call or the backoff sleep. Holding it for the
		// whole loop blocks writers (e.g. Calibrate) for the entire retry
		// window when the payload gateway is down.
		s.mu.RLock()
		reader := s.reader
		s.mu.RUnlock()
		if reader == nil {
			return Reading{}, last
		}
		value, err := reader()
		if err == nil {
			reading := Reading{ID: uuid.New(), SensorID: s.id, Value: value, At: time.Now().UTC()}
			s.mu.Lock()
			s.current = reading
			s.history = append(s.history, reading)
			s.mu.Unlock()
			return reading, nil
		}
		last = err
		time.Sleep(s.backoff)
	}
	return Reading{}, last
}

func (s *Sensor) Calibrate(offset float64) { s.mu.Lock(); s.current.Value += offset; s.mu.Unlock() }

func (r *Receiver) Ingest() (Reading, error) { return r.sensor.ReadWithRetry(3) }
