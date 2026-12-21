package main

import (
	"fmt"
	"strings"
	"time"
)

// Report is one host health snapshot posted by the agent.
type Report struct {
	Host              string   `json:"host"`
	Timestamp         int64    `json:"timestamp,omitempty"`
	DiskUsedPercent   float64  `json:"disk_used_percent"`
	MemoryUsedPercent float64  `json:"memory_used_percent"`
	Load1             float64  `json:"load1"`
	CPUCount          int      `json:"cpu_count,omitempty"`
	FailedServices    []string `json:"failed_services,omitempty"`
	UptimeSeconds     int64    `json:"uptime_seconds,omitempty"`
	ReceivedAt        int64    `json:"received_at,omitempty"` // set by plugin
}

type thresholds struct {
	Disk, Memory, Load float64
}

func (t thresholds) withDefaults() thresholds {
	if t.Disk <= 0 {
		t.Disk = 90
	}
	if t.Memory <= 0 {
		t.Memory = 90
	}
	if t.Load <= 0 {
		t.Load = 8
	}
	return t
}

// evaluate returns human-readable breaches; empty means healthy.
func evaluate(r Report, t thresholds) []string {
	t = t.withDefaults()
	var breaches []string
	if r.DiskUsedPercent >= t.Disk {
		breaches = append(breaches, fmt.Sprintf("disk %.1f%% ≥ %.0f%%", r.DiskUsedPercent, t.Disk))
	}
	if r.MemoryUsedPercent >= t.Memory {
		breaches = append(breaches, fmt.Sprintf("memory %.1f%% ≥ %.0f%%", r.MemoryUsedPercent, t.Memory))
	}
	load := r.Load1
	label := "load1"
	if r.CPUCount > 0 {
		load = r.Load1 / float64(r.CPUCount)
		label = "load1/cpu"
	}
	if load >= t.Load {
		breaches = append(breaches, fmt.Sprintf("%s %.2f ≥ %.2f", label, load, t.Load))
	}
	for _, svc := range r.FailedServices {
		breaches = append(breaches, "failed service: "+svc)
	}
	return breaches
}

func formatReport(r Report, breaches []string) string {
	var b strings.Builder
	icon := "✅"
	if len(breaches) > 0 {
		icon = "🚨"
	}
	fmt.Fprintf(&b, "#### %s Watchtower: `%s`\n", icon, r.Host)
	fmt.Fprintf(&b, "- disk %.1f%% · memory %.1f%% · load1 %.2f", r.DiskUsedPercent, r.MemoryUsedPercent, r.Load1)
	if r.CPUCount > 0 {
		fmt.Fprintf(&b, " (%d CPUs)", r.CPUCount)
	}
	b.WriteString("\n")
	if len(breaches) == 0 {
		b.WriteString("- healthy: no threshold breaches\n")
	}
	for _, br := range breaches {
		fmt.Fprintf(&b, "- ⚠️ %s\n", br)
	}
	return b.String()
}

func reportAge(r Report, now time.Time) string {
	if r.ReceivedAt == 0 {
		return "unknown age"
	}
	d := now.Sub(time.Unix(r.ReceivedAt, 0)).Round(time.Second)
	return d.String() + " ago"
}
