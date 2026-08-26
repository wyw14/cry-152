package model

import (
	"fmt"
	"sort"
	"strings"
)

type ModelProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewModelProfile() ModelProfile {
	values := map[string]int{
		"scene":    1,
		"cue":      2,
		"motion":   3,
		"session":  4,
		"snapshot": 5,
		"command":  6,
	}
	return ModelProfile{Primary: "scene", Secondary: "cue", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p ModelProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p ModelProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p ModelProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p ModelProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func ModelCapability() map[string]any {
	p := NewModelProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func ModelLabels() []string { return NewModelProfile().Names() }

func ModelScore() int {
	p := NewModelProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
