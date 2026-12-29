package service

import (
	"testing"
	"time"
)

func TestFinalizeOperationalOrDegradedThreshold(t *testing.T) {
	if monitorDegradedThreshold != 10*time.Second {
		t.Fatalf("monitorDegradedThreshold = %s, want 10s", monitorDegradedThreshold)
	}

	tests := []struct {
		name    string
		latency time.Duration
		status  string
	}{
		{name: "below threshold remains operational", latency: monitorDegradedThreshold - time.Millisecond, status: MonitorStatusOperational},
		{name: "at threshold is degraded", latency: monitorDegradedThreshold, status: MonitorStatusDegraded},
		{name: "above threshold is degraded", latency: monitorDegradedThreshold + time.Millisecond, status: MonitorStatusDegraded},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			latencyMs := int(tt.latency / time.Millisecond)
			result := finalizeOperationalOrDegraded(&CheckResult{}, tt.latency, latencyMs)
			if result.Status != tt.status {
				t.Fatalf("status = %q, want %q", result.Status, tt.status)
			}
		})
	}
}
