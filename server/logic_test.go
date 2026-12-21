package main

import "testing"

func TestEvaluateHealthy(t *testing.T) {
	r := Report{Host: "web-1", DiskUsedPercent: 50, MemoryUsedPercent: 60, Load1: 1.2, CPUCount: 4}
	if b := evaluate(r, thresholds{}); len(b) != 0 {
		t.Errorf("healthy report breached: %v", b)
	}
}

func TestEvaluateBreaches(t *testing.T) {
	r := Report{Host: "web-1", DiskUsedPercent: 95, MemoryUsedPercent: 92, Load1: 40, CPUCount: 4,
		FailedServices: []string{"nginx.service"}}
	b := evaluate(r, thresholds{})
	if len(b) != 4 {
		t.Errorf("want 4 breaches, got %v", b)
	}
}

func TestLoadPerCPU(t *testing.T) {
	// Load 12 on 4 CPUs = 3/cpu, under default raw threshold logic via per-cpu.
	r := Report{Host: "db-1", Load1: 12, CPUCount: 4}
	if b := evaluate(r, thresholds{Load: 8}); len(b) != 0 {
		t.Errorf("per-cpu load should not breach: %v", b)
	}
	r.CPUCount = 0
	if b := evaluate(r, thresholds{Load: 8}); len(b) != 1 {
		t.Errorf("raw load should breach: %v", b)
	}
}
