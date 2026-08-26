package estop

import (
	"fmt"
	"sort"
	"strings"
)

type EstopProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewEstopProfile() EstopProfile {
	values := map[string]int{
		"alarm":        1,
		"latched":      2,
		"acknowledged": 3,
		"resetting":    4,
		"armed":        5,
		"blocked":      6,
	}
	return EstopProfile{Primary: "alarm", Secondary: "latched", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p EstopProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p EstopProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p EstopProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p EstopProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func EstopCapability() map[string]any {
	p := NewEstopProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func EstopLabels() []string { return NewEstopProfile().Names() }

func EstopScore() int {
	p := NewEstopProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
