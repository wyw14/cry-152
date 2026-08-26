package load

import (
    "errors"
    "testing"
    "time"
)

func TestLoadRetryBackoffDoesNotHoldSensorReadLock(t *testing.T) {
    sensor := NewSensor("s1", 150*time.Millisecond)
    started := make(chan struct{}, 1)
    sensor.SetReader(func() (float64, error) { select { case started <- struct{}{}: default: }; return 0, errors.New("network") })
    go sensor.ReadWithRetry(2)
    <-started
    done := make(chan struct{})
    go func(){ sensor.Calibrate(1); close(done) }()
    select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("calibration blocked behind retry backoff") }
}
