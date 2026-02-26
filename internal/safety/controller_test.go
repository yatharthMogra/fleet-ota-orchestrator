package safety

import (
	"testing"
	"time"

	"tesla-1/internal/config"
)

func TestShouldRollback(t *testing.T) {
	controller := NewController(config.SafetyConfig{})
	denylist := []string{"CRITICAL_BOOT_FAILURE"}

	if !controller.ShouldRollback(0.25, denylist, 3, 10, "") {
		t.Fatalf("expected rollback due to failure rate")
	}
	if !controller.ShouldRollback(0.25, denylist, 1, 10, "CRITICAL_BOOT_FAILURE") {
		t.Fatalf("expected rollback due to denylist")
	}
}

func TestRegionBreakerOpen(t *testing.T) {
	controller := NewController(config.SafetyConfig{
		RegionalFailureThreshold: 0.5,
		RegionalSampleSize:       4,
		HalfOpenCooldown:         1 * time.Millisecond,
	})
	controller.Observe("us-east", false)
	controller.Observe("us-east", false)
	controller.Observe("us-east", true)
	state := controller.Observe("us-east", false)
	if state != BreakerOpen {
		t.Fatalf("expected breaker open, got %s", state)
	}
}
