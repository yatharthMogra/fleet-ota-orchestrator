package kafka

import (
	"context"
	"time"

	"tesla-1/internal/campaign"
	"tesla-1/internal/observability"
	"tesla-1/internal/store"
)

type DeviceEventHandler interface {
	HandleDeviceEvent(ctx context.Context, event campaign.DeviceEvent) error
}

type StatusConsumer struct {
	repo    store.Repository
	handler DeviceEventHandler
	metrics *observability.Metrics
}

func NewStatusConsumer(repo store.Repository, handler DeviceEventHandler, metrics *observability.Metrics) *StatusConsumer {
	return &StatusConsumer{repo: repo, handler: handler, metrics: metrics}
}

func (c *StatusConsumer) Consume(ctx context.Context, envelope Envelope) error {
	if ok := c.repo.MarkEventProcessed(ctx, envelope.EventID); !ok {
		return nil
	}
	deviceEvent := ToDeviceEvent(envelope)
	if err := c.handler.HandleDeviceEvent(ctx, deviceEvent); err != nil {
		retryDelay := backoffWithJitter(envelope.Attempt)
		c.repo.EnqueueRetry(ctx, store.RetryItem{
			Event:       deviceEvent,
			AvailableAt: time.Now().UTC().Add(retryDelay),
			Reason:      err.Error(),
		})
		c.metrics.IncRetry(envelope.CampaignID, envelope.Attempt, "consume_failed")
		return err
	}
	return nil
}
