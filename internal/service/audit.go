package service

import (
	"fmt"
	"time"
)

type AuditRecord struct {
	Name  string
	Value string
	At    time.Time
}

func (r *Runtime) AuditRecords() []AuditRecord {
	return []AuditRecord{
		{Name: "session", Value: string(r.Show.Session().State), At: time.Now().UTC()},
		{Name: "generation", Value: fmt.Sprintf("%d", r.Show.Generation()), At: time.Now().UTC()},
		{Name: "journal", Value: fmt.Sprintf("%d", r.Journal.Count("")), At: time.Now().UTC()},
		{Name: "zones", Value: fmt.Sprintf("%d", len(r.Guard.Active())), At: time.Now().UTC()},
		{Name: "alarms", Value: fmt.Sprintf("%d", len(r.Estop.Active())), At: time.Now().UTC()},
	}
}

func (r *Runtime) AuditDigest() string {
	records := r.AuditRecords()
	value := ""
	for _, record := range records {
		value += record.Name + "=" + record.Value + ";"
	}
	return value
}

func (r *Runtime) AuditHealthy() bool {
	for _, record := range r.AuditRecords() {
		if record.Name == "alarms" && record.Value != "0" {
			return false
		}
	}
	return true
}
