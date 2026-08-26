package show

import (
	"fmt"
	"sort"
	"strings"
)

type ShowProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewShowProfile() ShowProfile {
	values := map[string]int{
		"rehearsing": 1,
		"armed":      2,
		"running":    3,
		"held":       4,
		"stopping":   5,
		"closed":     6,
	}
	return ShowProfile{Primary: "rehearsing", Secondary: "armed", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p ShowProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p ShowProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p ShowProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p ShowProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func ShowCapability() map[string]any {
	p := NewShowProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func ShowLabels() []string { return NewShowProfile().Names() }

func ShowScore() int {
	p := NewShowProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
