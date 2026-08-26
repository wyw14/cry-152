package brake

import (
	"fmt"
	"sort"
	"strings"
)

type BrakeProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewBrakeProfile() BrakeProfile {
	values := map[string]int{
		"proof":   1,
		"hold":    2,
		"release": 3,
		"timeout": 4,
		"sensor":  5,
		"journal": 6,
	}
	return BrakeProfile{Primary: "proof", Secondary: "hold", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p BrakeProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p BrakeProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p BrakeProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p BrakeProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func BrakeCapability() map[string]any {
	p := NewBrakeProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func BrakeLabels() []string { return NewBrakeProfile().Names() }

func BrakeScore() int {
	p := NewBrakeProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
