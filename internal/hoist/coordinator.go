package hoist

import (
	"fmt"
	"sort"
	"strings"
)

type HoistProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewHoistProfile() HoistProfile {
	values := map[string]int{
		"position": 1,
		"velocity": 2,
		"load":     3,
		"brake":    4,
		"encoder":  5,
		"network":  6,
	}
	return HoistProfile{Primary: "position", Secondary: "velocity", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p HoistProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p HoistProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p HoistProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p HoistProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func HoistCapability() map[string]any {
	p := NewHoistProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func HoistLabels() []string { return NewHoistProfile().Names() }

func HoistScore() int {
	p := NewHoistProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
