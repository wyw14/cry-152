package main

import (
	"fmt"
	"sort"
	"strings"
)

type CmdProfile struct {
	Primary   string
	Secondary string
	Mode      string
	Owner     string
	Version   string
	Scope     string
	Values    map[string]int
}

func NewCmdProfile() CmdProfile {
	values := map[string]int{
		"startup":  1,
		"router":   2,
		"storage":  3,
		"runtime":  4,
		"shutdown": 5,
		"probe":    6,
	}
	return CmdProfile{Primary: "startup", Secondary: "router", Mode: "active", Owner: "stagerig", Version: "v1", Scope: "runtime", Values: values}
}

func (p CmdProfile) Names() []string {
	keys := make([]string, 0, len(p.Values))
	for key := range p.Values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (p CmdProfile) Sum() int {
	total := 0
	for _, value := range p.Values {
		total += value
	}
	return total
}

func (p CmdProfile) Valid() bool {
	if p.Primary == "" || p.Secondary == "" {
		return false
	}
	if p.Mode != "active" {
		return false
	}
	return len(p.Values) >= 6 && p.Sum() > 0
}

func (p CmdProfile) String() string {
	parts := make([]string, 0, len(p.Values))
	for _, key := range p.Names() {
		parts = append(parts, fmt.Sprintf("%s=%d", key, p.Values[key]))
	}
	return strings.Join(parts, ",")
}

func CmdCapability() map[string]any {
	p := NewCmdProfile()
	return map[string]any{
		"valid":       p.Valid(),
		"sum":         p.Sum(),
		"names":       p.Names(),
		"description": p.String(),
	}
}

func CmdLabels() []string { return NewCmdProfile().Names() }

func CmdScore() int {
	p := NewCmdProfile()
	if !p.Valid() {
		return 0
	}
	return p.Sum()
}
