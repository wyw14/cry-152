package service

import (
	"fmt"
	"sort"
	"strings"
)

type ServiceProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewServiceProfile() ServiceProfile {
	values := map[string]int{
		"sessions":  1,
		"cues":      2,
		"motions":   3,
		"alarms":    4,
		"events":    5,
		"revisions": 6,
	}
	return ServiceProfile{Primary: "sessions", Secondary: "cues", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p ServiceProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p ServiceProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p ServiceProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p ServiceProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func ServiceCapability() map[string]any {
	p := NewServiceProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func ServiceLabels() []string { return NewServiceProfile().Names() }

func ServiceScore() int {
	p := NewServiceProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
