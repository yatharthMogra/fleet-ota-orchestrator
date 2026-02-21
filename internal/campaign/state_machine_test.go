package campaign

import "testing"

func TestValidTransition(t *testing.T) {
	if !ValidTransition(DeviceScheduled, DeviceStarted) {
		t.Fatalf("expected scheduled -> started to be valid")
	}
	if ValidTransition(DeviceSucceeded, DeviceFailed) {
		t.Fatalf("expected succeeded -> failed to be invalid")
	}
}
