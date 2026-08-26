package brake

import (
	"fmt"
	"github.com/google/uuid"
)

func Evaluate(session uuid.UUID, device string, load float64, limit float64) Proof {
	return Proof{ID: uuid.New(), SessionID: session, DeviceID: device, Ready: load <= limit}
}

func Describe(proof Proof) string {
	if proof.Ready {
		return fmt.Sprintf("%s brake ready", proof.DeviceID)
	}
	return fmt.Sprintf("%s brake not ready", proof.DeviceID)
}

func (c *Coordinator) LinkMotion(name string) <-chan Proof { return c.Subscribe(name + "-planner") }

func (c *Coordinator) LinkJournal(name string) <-chan Proof { return c.Subscribe(name + "-journal") }
