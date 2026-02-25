package kafka

import (
	"context"
	"math/rand"
	"time"

	"tesla-1/internal/observability"
	"tesla-1/internal/store"
)

const maxAttempts = 5

func backoffWithJitter(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	base := time.Minute * time.Duration(1<<min(attempt-1, 4))
	jitter := time.Duration(rand.Int63n(int64(base / 4)))
	return base + jitter
}

func DrainRetryQueue(ctx context.Context, repo store.Repository, publisher Publisher, metrics *observability.Metrics) error {
	due := repo.PopDueRetries(ctx, time.Now().UTC())
	for _, item := range due {
		if item.Event.Attempt >= maxAttempts {
			repo.IncrementDLQ(ctx)
			metrics.SetDLQDepth(repo.DLQDepth(ctx))
			continue
		}

		nextAttempt := item.Event.Attempt + 1
		envelope := Envelope{
			EventID:       item.Event.EventID,
			CorrelationID: item.Event.CorrelationID,
			CampaignID:    item.Event.CampaignID,
			DeviceID:      item.Event.DeviceID,
			Attempt:       nextAttempt,
			EventType:     item.Event.EventType,
			EventTS:       time.Now().UTC(),
			PayloadVer:    "v1",
			Payload: map[string]interface{}{
				"region":       item.Event.Region,
				"model":        item.Event.Model,
				"errorCode":    item.Event.ErrorCode,
				"errorMessage": item.Event.ErrorMessage,
				"durationMs":   item.Event.DurationMs,
			},
		}
		if err := publisher.Publish(ctx, TopicUpdateRetry, envelope); err != nil {
			return err
		}
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
