package cue

import (
	"fmt"
	"sort"
	"strings"
)

type CueProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewCueProfile() CueProfile {
	values := map[string]int{
		"loaded":     1,
		"validated":  2,
		"queued":     3,
		"held":       4,
		"dispatched": 5,
		"completed":  6,
	}
	return CueProfile{Primary: "loaded", Secondary: "validated", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p CueProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p CueProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p CueProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p CueProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func CueCapability() map[string]any {
	p := NewCueProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func CueLabels() []string { return NewCueProfile().Names() }

func CueScore() int {
	p := NewCueProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
