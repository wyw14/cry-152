package api

import (
	"fmt"
	"sort"
	"strings"
)

type ApiProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewApiProfile() ApiProfile {
	values := map[string]int{
		"operations": 1,
		"equipment":  2,
		"interlocks": 3,
		"incidents":  4,
		"status":     5,
		"health":     6,
	}
	return ApiProfile{Primary: "operations", Secondary: "equipment", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p ApiProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p ApiProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p ApiProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p ApiProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func ApiCapability() map[string]any {
	p := NewApiProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func ApiLabels() []string { return NewApiProfile().Names() }

func ApiScore() int {
	p := NewApiProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
