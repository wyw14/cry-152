package hoist

import (
	"errors"
	"fmt"
	"github.com/wyw14/cry-152/internal/model"
)

func (e *Executor) FailOverload(command *model.Command) error {
	e.device.SetFailure(command.ID.String(), ErrOverload)
	err := e.Execute(command)
	if err == nil {
		return errors.New("expected overload")
	}
	return err
}

func IsOverload(err error) bool { return errors.Is(err, ErrOverload) }

func WrapDeviceError(device string, err error) error { return fmt.Errorf("device %s: %v", device, err) }

func (e *Executor) PositionCount() int { return len(e.Records()) }
