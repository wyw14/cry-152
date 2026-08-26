package load

import (
	"fmt"
	"sort"
	"strings"
)

type LoadProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewLoadProfile() LoadProfile {
	values := map[string]int{
		"raw":      1,
		"filtered": 2,
		"offset":   3,
		"limit":    4,
		"drift":    5,
		"sample":   6,
	}
	return LoadProfile{Primary: "raw", Secondary: "filtered", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p LoadProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p LoadProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p LoadProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p LoadProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func LoadCapability() map[string]any {
	p := NewLoadProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func LoadLabels() []string { return NewLoadProfile().Names() }

func LoadScore() int {
	p := NewLoadProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
