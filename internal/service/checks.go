package service

import (
	"context"
	"fmt"
	"github.com/wyw14/cry-152/internal/model"
	"time"
)

type Check struct {
	Name   string
	Passed bool
	Detail string
	At     time.Time
}

func (r *Runtime) Checks(ctx context.Context) []Check {
	checks := make([]Check, 0, 6)
	checks = append(checks, r.checkSession(), r.checkZones(), r.checkDevices(), r.checkJournal(), r.checkScene())
	select {
	case <-ctx.Done():
		checks = append(checks, Check{Name: "context", Detail: ctx.Err().Error(), At: time.Now().UTC()})
	default:
		checks = append(checks, Check{Name: "context", Passed: true, Detail: "available", At: time.Now().UTC()})
	}
	return checks
}
func (r *Runtime) checkSession() Check {
	state := r.Show.Session().State
	return Check{Name: "session", Passed: state != model.StateClosed, Detail: string(state), At: time.Now().UTC()}
}
func (r *Runtime) checkZones() Check {
	clear := len(r.Guard.Active()) == 0
	detail := "clear"
	if !clear {
		detail = "occupied"
	}
	return Check{Name: "zones", Passed: clear, Detail: detail, At: time.Now().UTC()}
}
func (r *Runtime) checkDevices() Check {
	healthy := r.Hoist.Healthy() && r.Curtain.SessionActive()
	detail := "ready"
	if !healthy {
		detail = "degraded"
	}
	return Check{Name: "devices", Passed: healthy, Detail: detail, At: time.Now().UTC()}
}
func (r *Runtime) checkJournal() Check {
	count := r.Journal.Count("")
	return Check{Name: "journal", Passed: count >= 0, Detail: fmt.Sprintf("%d events", count), At: time.Now().UTC()}
}
func (r *Runtime) checkScene() Check {
	valid := len(r.Scene.Cues) > 0
	detail := "loaded"
	if !valid {
		detail = "empty"
	}
	return Check{Name: "scene", Passed: valid, Detail: detail, At: time.Now().UTC()}
}
func (r *Runtime) CheckSummary(ctx context.Context) map[string]any {
	checks := r.Checks(ctx)
	passed := 0
	for _, check := range checks {
		if check.Passed {
			passed++
		}
	}
	return map[string]any{"passed": passed, "total": len(checks), "checks": checks}
}
func (r *Runtime) Healthy(ctx context.Context) bool {
	summary := r.CheckSummary(ctx)
	return summary["passed"].(int) == summary["total"].(int)
}
