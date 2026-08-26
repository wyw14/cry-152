package zone

import (
	"fmt"
	"sort"
	"strings"
)

type ZoneProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewZoneProfile() ZoneProfile {
	values := map[string]int{
		"stage-left":  1,
		"stage-right": 2,
		"fly-rail":    3,
		"trap":        4,
		"audience":    5,
		"rear":        6,
	}
	return ZoneProfile{Primary: "stage-left", Secondary: "stage-right", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p ZoneProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p ZoneProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p ZoneProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p ZoneProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func ZoneCapability() map[string]any {
	p := NewZoneProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func ZoneLabels() []string { return NewZoneProfile().Names() }

func ZoneScore() int {
	p := NewZoneProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
