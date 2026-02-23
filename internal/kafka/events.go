package kafka

import (
	"time"

	"tesla-1/internal/campaign"
)

const (
	TopicUpdateCommand = "update.command"
	TopicUpdateStatus  = "update.status"
	TopicUpdateRetry   = "update.retry"
	TopicUpdateDLQ     = "update.dlq"
)

type Envelope struct {
	EventID       string                 `json:"event_id"`
	CorrelationID string                 `json:"correlation_id"`
	CampaignID    string                 `json:"campaign_id"`
	DeviceID      string                 `json:"device_id"`
	Attempt       int                    `json:"attempt"`
	EventType     string                 `json:"event_type"`
	EventTS       time.Time              `json:"event_ts"`
	PayloadVer    string                 `json:"payload_version"`
	Payload       map[string]interface{} `json:"payload"`
}

func ToDeviceEvent(e Envelope) campaign.DeviceEvent {
	event := campaign.DeviceEvent{
		EventID:       e.EventID,
		CorrelationID: e.CorrelationID,
		CampaignID:    e.CampaignID,
		DeviceID:      e.DeviceID,
		Attempt:       e.Attempt,
		EventType:     e.EventType,
		EventTS:       e.EventTS,
	}
	if v, ok := e.Payload["region"].(string); ok {
		event.Region = v
	}
	if v, ok := e.Payload["model"].(string); ok {
		event.Model = v
	}
	if v, ok := e.Payload["errorCode"].(string); ok {
		event.ErrorCode = v
	}
	if v, ok := e.Payload["errorMessage"].(string); ok {
		event.ErrorMessage = v
	}
	if v, ok := e.Payload["durationMs"].(float64); ok {
		event.DurationMs = int64(v)
	}
	return event
}
