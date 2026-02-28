package campaign

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tesla-1/internal/observability"
	"tesla-1/internal/safety"
)

type Repository interface {
	CreateCampaign(ctx context.Context, c Campaign) error
	GetCampaign(ctx context.Context, campaignID string) (Campaign, error)
	ListDeviceStates(ctx context.Context, campaignID, status string) ([]DeviceCampaignState, error)
	UpsertDeviceState(ctx context.Context, s DeviceCampaignState, expectedVersion int) error
	GetDeviceState(ctx context.Context, campaignID, deviceID string) (DeviceCampaignState, error)
	AppendEvent(ctx context.Context, event DeviceEvent) error
	DeviceHistory(ctx context.Context, deviceID string) ([]DeviceEvent, error)
}

type Service struct {
	repo    Repository
	safety  *safety.Controller
	metrics *observability.Metrics
}

func NewService(repo Repository, safetyController *safety.Controller, metrics *observability.Metrics) *Service {
	return &Service{repo: repo, safety: safetyController, metrics: metrics}
}

func (s *Service) CreateCampaign(ctx context.Context, c Campaign) error {
	if c.Name == "" || c.DesiredVersion == "" {
		return errors.New("name and desiredVersion are required")
	}
	if len(c.Targeting.Models) == 0 || len(c.Targeting.Regions) == 0 {
		return errors.New("at least one model and region must be targeted")
	}
	if len(c.WavePolicy.Percentages) == 0 {
		return errors.New("wave policy percentages required")
	}
	c.Status = CampaignDraft
	now := time.Now().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now
	return s.repo.CreateCampaign(ctx, c)
}

func (s *Service) GetCampaign(ctx context.Context, campaignID string) (Campaign, error) {
	return s.repo.GetCampaign(ctx, campaignID)
}

func (s *Service) UpdateCampaignStatus(ctx context.Context, campaignID string, status CampaignStatus) (Campaign, error) {
	c, err := s.repo.GetCampaign(ctx, campaignID)
	if err != nil {
		return Campaign{}, err
	}
	switch status {
	case CampaignRunning, CampaignPaused, CampaignAborted, CampaignComplete:
	default:
		return Campaign{}, fmt.Errorf("unsupported status: %s", status)
	}
	c.Status = status
	c.UpdatedAt = time.Now().UTC()
	if err := s.repo.CreateCampaign(ctx, c); err != nil {
		return Campaign{}, err
	}
	return c, nil
}

func (s *Service) HandleDeviceEvent(ctx context.Context, event DeviceEvent) error {
	state, err := s.repo.GetDeviceState(ctx, event.CampaignID, event.DeviceID)
	if err != nil {
		state = DeviceCampaignState{
			CampaignID:     event.CampaignID,
			DeviceID:       event.DeviceID,
			Region:         event.Region,
			Model:          event.Model,
			CurrentVersion: "",
			DesiredVersion: "",
			State:          DeviceScheduled,
			Version:        0,
		}
	}

	nextState := mapEventToState(event.EventType)
	if nextState == "" {
		return fmt.Errorf("unsupported event type: %s", event.EventType)
	}

	if err := ApplyTransition(&state, nextState, event.ErrorMessage); err != nil {
		return err
	}

	if nextState == DeviceStarted {
		now := time.Now().UTC()
		state.StartedAt = &now
	}
	if nextState == DeviceSucceeded || nextState == DeviceFailed || nextState == DeviceRolledBack {
		now := time.Now().UTC()
		state.CompletedAt = &now
	}
	if nextState == DeviceFailed {
		state.RetryCount++
	}

	expectedVersion := state.Version - 1
	if err := s.repo.UpsertDeviceState(ctx, state, expectedVersion); err != nil {
		if errors.Is(err, ErrVersionConflict) {
			return fmt.Errorf("optimistic lock conflict for %s/%s", event.CampaignID, event.DeviceID)
		}
		return err
	}
	if err := s.repo.AppendEvent(ctx, event); err != nil {
		return err
	}

	s.metrics.ObserveStatusEvent(event.CampaignID, event.Region, event.Model, string(nextState), event.DurationMs)
	breakerState := s.safety.Observe(event.Region, nextState == DeviceSucceeded)
	s.metrics.ObserveBreakerTransition(event.Region, string(breakerState))

	campaignDef, err := s.repo.GetCampaign(ctx, event.CampaignID)
	if err == nil && nextState == DeviceFailed {
		deviceStates, _ := s.repo.ListDeviceStates(ctx, event.CampaignID, "")
		failures := 0
		for _, d := range deviceStates {
			if d.State == DeviceFailed {
				failures++
			}
		}
		if s.safety.ShouldRollback(
			campaignDef.RollbackPolicy.CriticalFailureRate,
			campaignDef.RollbackPolicy.FailureDenylist,
			failures,
			len(deviceStates),
			event.ErrorCode,
		) {
			s.metrics.ObserveRollback(event.CampaignID, "policy_triggered")
			_, _ = s.UpdateCampaignStatus(ctx, event.CampaignID, CampaignPaused)
		}
	}

	return nil
}

func (s *Service) ListCampaignDevices(ctx context.Context, campaignID, status string) ([]DeviceCampaignState, error) {
	return s.repo.ListDeviceStates(ctx, campaignID, status)
}

func (s *Service) DeviceHistory(ctx context.Context, deviceID string) ([]DeviceEvent, error) {
	return s.repo.DeviceHistory(ctx, deviceID)
}

func mapEventToState(eventType string) DeviceUpdateState {
	switch eventType {
	case "update.scheduled":
		return DeviceScheduled
	case "update.started":
		return DeviceStarted
	case "update.succeeded":
		return DeviceSucceeded
	case "update.failed":
		return DeviceFailed
	case "update.rolled_back":
		return DeviceRolledBack
	default:
		return ""
	}
}
