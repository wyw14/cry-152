package motion

import (
	"fmt"
	"sort"
	"strings"
)

type MotionProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewMotionProfile() MotionProfile {
	values := map[string]int{
		"queued":    1,
		"planned":   2,
		"executing": 3,
		"waiting":   4,
		"complete":  5,
		"failed":    6,
	}
	return MotionProfile{Primary: "queued", Secondary: "planned", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p MotionProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p MotionProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p MotionProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p MotionProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func MotionCapability() map[string]any {
	p := NewMotionProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func MotionLabels() []string { return NewMotionProfile().Names() }

func MotionScore() int {
	p := NewMotionProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
