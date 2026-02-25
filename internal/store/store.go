package store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"tesla-1/internal/campaign"
)

type RetryItem struct {
	Event       campaign.DeviceEvent
	AvailableAt time.Time
	Reason      string
}

type Repository interface {
	CreateCampaign(ctx context.Context, c campaign.Campaign) error
	GetCampaign(ctx context.Context, campaignID string) (campaign.Campaign, error)
	ListDeviceStates(ctx context.Context, campaignID, status string) ([]campaign.DeviceCampaignState, error)
	UpsertDeviceState(ctx context.Context, s campaign.DeviceCampaignState, expectedVersion int) error
	GetDeviceState(ctx context.Context, campaignID, deviceID string) (campaign.DeviceCampaignState, error)
	AppendEvent(ctx context.Context, event campaign.DeviceEvent) error
	DeviceHistory(ctx context.Context, deviceID string) ([]campaign.DeviceEvent, error)
	MarkEventProcessed(ctx context.Context, eventID string) bool
	EnqueueRetry(ctx context.Context, item RetryItem)
	PopDueRetries(ctx context.Context, now time.Time) []RetryItem
	DLQDepth(ctx context.Context) int
	IncrementDLQ(ctx context.Context)
}

type InMemoryRepository struct {
	mu           sync.RWMutex
	campaigns    map[string]campaign.Campaign
	deviceStates map[string]campaign.DeviceCampaignState
	deviceEvents []campaign.DeviceEvent
	processed    map[string]struct{}
	retryQueue   []RetryItem
	dlqDepth     int
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		campaigns:    make(map[string]campaign.Campaign),
		deviceStates: make(map[string]campaign.DeviceCampaignState),
		processed:    make(map[string]struct{}),
	}
}

func (r *InMemoryRepository) CreateCampaign(_ context.Context, c campaign.Campaign) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.campaigns[c.ID] = c
	return nil
}

func (r *InMemoryRepository) GetCampaign(_ context.Context, campaignID string) (campaign.Campaign, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.campaigns[campaignID]
	if !ok {
		return campaign.Campaign{}, fmt.Errorf("campaign %s not found", campaignID)
	}
	return c, nil
}

func (r *InMemoryRepository) ListDeviceStates(_ context.Context, campaignID, status string) ([]campaign.DeviceCampaignState, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]campaign.DeviceCampaignState, 0)
	for _, state := range r.deviceStates {
		if state.CampaignID != campaignID {
			continue
		}
		if status != "" && string(state.State) != status {
			continue
		}
		out = append(out, state)
	}
	return out, nil
}

func (r *InMemoryRepository) UpsertDeviceState(_ context.Context, s campaign.DeviceCampaignState, expectedVersion int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := s.CampaignID + ":" + s.DeviceID
	current, ok := r.deviceStates[key]
	if ok && current.Version != expectedVersion {
		return campaign.ErrVersionConflict
	}
	if !ok {
		s.Version = 1
	} else {
		s.Version = current.Version + 1
	}
	s.UpdatedAt = time.Now().UTC()
	r.deviceStates[key] = s
	return nil
}

func (r *InMemoryRepository) GetDeviceState(_ context.Context, campaignID, deviceID string) (campaign.DeviceCampaignState, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key := campaignID + ":" + deviceID
	state, ok := r.deviceStates[key]
	if !ok {
		return campaign.DeviceCampaignState{}, fmt.Errorf("device state not found: %s", key)
	}
	return state, nil
}

func (r *InMemoryRepository) AppendEvent(_ context.Context, event campaign.DeviceEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deviceEvents = append(r.deviceEvents, event)
	return nil
}

func (r *InMemoryRepository) DeviceHistory(_ context.Context, deviceID string) ([]campaign.DeviceEvent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]campaign.DeviceEvent, 0)
	for _, event := range r.deviceEvents {
		if event.DeviceID == deviceID {
			out = append(out, event)
		}
	}
	return out, nil
}

func (r *InMemoryRepository) MarkEventProcessed(_ context.Context, eventID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.processed[eventID]; exists {
		return false
	}
	r.processed[eventID] = struct{}{}
	return true
}

func (r *InMemoryRepository) EnqueueRetry(_ context.Context, item RetryItem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.retryQueue = append(r.retryQueue, item)
}

func (r *InMemoryRepository) PopDueRetries(_ context.Context, now time.Time) []RetryItem {
	r.mu.Lock()
	defer r.mu.Unlock()
	due := make([]RetryItem, 0)
	remaining := make([]RetryItem, 0, len(r.retryQueue))
	for _, item := range r.retryQueue {
		if item.AvailableAt.Before(now) || item.AvailableAt.Equal(now) {
			due = append(due, item)
		} else {
			remaining = append(remaining, item)
		}
	}
	r.retryQueue = remaining
	return due
}

func (r *InMemoryRepository) DLQDepth(_ context.Context) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.dlqDepth
}

func (r *InMemoryRepository) IncrementDLQ(_ context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dlqDepth++
}
