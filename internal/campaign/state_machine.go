package campaign

import (
	"errors"
	"fmt"
)

var ErrVersionConflict = errors.New("version conflict")

func ValidTransition(from, to DeviceUpdateState) bool {
	switch from {
	case DeviceScheduled:
		return to == DeviceStarted || to == DeviceFailed
	case DeviceStarted:
		return to == DeviceSucceeded || to == DeviceFailed
	case DeviceFailed:
		return to == DeviceRolledBack || to == DeviceStarted
	case DeviceSucceeded:
		return false
	case DeviceRolledBack:
		return false
	default:
		return false
	}
}

func ApplyTransition(current *DeviceCampaignState, next DeviceUpdateState, errorMessage string) error {
	if !ValidTransition(current.State, next) {
		return fmt.Errorf("invalid transition: %s -> %s", current.State, next)
	}
	current.State = next
	current.LastError = errorMessage
	current.Version++
	return nil
}
