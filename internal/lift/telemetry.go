package lift

import (
	"fmt"
	"sort"
	"strings"
)

type LiftProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewLiftProfile() LiftProfile {
	values := map[string]int{
		"height":   1,
		"velocity": 2,
		"brake":    3,
		"platform": 4,
		"encoder":  5,
		"network":  6,
	}
	return LiftProfile{Primary: "height", Secondary: "velocity", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p LiftProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p LiftProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p LiftProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p LiftProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func LiftCapability() map[string]any {
	p := NewLiftProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func LiftLabels() []string { return NewLiftProfile().Names() }

func LiftScore() int {
	p := NewLiftProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
