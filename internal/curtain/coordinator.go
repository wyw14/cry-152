package curtain

import (
	"fmt"
	"sort"
	"strings"
)

type CurtainProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewCurtainProfile() CurtainProfile {
	values := map[string]int{
		"open":     1,
		"closed":   2,
		"moving":   3,
		"position": 4,
		"motor":    5,
		"feedback": 6,
	}
	return CurtainProfile{Primary: "open", Secondary: "closed", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p CurtainProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p CurtainProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p CurtainProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p CurtainProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func CurtainCapability() map[string]any {
	p := NewCurtainProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func CurtainLabels() []string { return NewCurtainProfile().Names() }

func CurtainScore() int {
	p := NewCurtainProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
