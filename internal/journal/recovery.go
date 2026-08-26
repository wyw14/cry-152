package journal

import (
	"fmt"
	"sort"
	"strings"
)

type JournalProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewJournalProfile() JournalProfile {
	values := map[string]int{
		"motion":   1,
		"safety":   2,
		"show":     3,
		"curtain":  4,
		"zone":     5,
		"recovery": 6,
	}
	return JournalProfile{Primary: "motion", Secondary: "safety", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p JournalProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p JournalProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p JournalProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p JournalProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func JournalCapability() map[string]any {
	p := NewJournalProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func JournalLabels() []string { return NewJournalProfile().Names() }

func JournalScore() int {
	p := NewJournalProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
