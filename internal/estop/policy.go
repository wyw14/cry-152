package estop

import (
	"errors"
	"github.com/wyw14/cry-152/internal/hoist"
)

type Policy struct{ controller *Controller }

func NewPolicy(controller *Controller) *Policy { return &Policy{controller: controller} }
func (p *Policy) Evaluate(err error) bool {
	if errors.Is(err, hoist.ErrOverload) {
		p.controller.Trigger("overload", "hoist", 1)
		return true
	}
	return false
}
func (p *Policy) ResetIfSafe() bool { return p.controller.Reset() }
