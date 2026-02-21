package campaign

import "time"

type CampaignStatus string

const (
	CampaignDraft    CampaignStatus = "DRAFT"
	CampaignRunning  CampaignStatus = "RUNNING"
	CampaignPaused   CampaignStatus = "PAUSED"
	CampaignAborted  CampaignStatus = "ABORTED"
	CampaignComplete CampaignStatus = "COMPLETE"
)

type DeviceUpdateState string

const (
	DeviceScheduled  DeviceUpdateState = "SCHEDULED"
	DeviceStarted    DeviceUpdateState = "STARTED"
	DeviceSucceeded  DeviceUpdateState = "SUCCEEDED"
	DeviceFailed     DeviceUpdateState = "FAILED"
	DeviceRolledBack DeviceUpdateState = "ROLLED_BACK"
)

type Targeting struct {
	Models         []string `json:"models"`
	Regions        []string `json:"regions"`
	CurrentVersion string   `json:"currentVersion"`
}

type WavePolicy struct {
	Percentages  []int         `json:"percentages"`
	MinSoakTime  time.Duration `json:"minSoakTime"`
	MaxBatchSize int           `json:"maxBatchSize"`
}

type RollbackPolicy struct {
	CriticalFailureRate float64  `json:"criticalFailureRate"`
	FailureDenylist     []string `json:"failureDenylist"`
	CohortOnly          bool     `json:"cohortOnly"`
}

type Campaign struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	DesiredVersion string         `json:"desiredVersion"`
	Targeting      Targeting      `json:"targeting"`
	WavePolicy     WavePolicy     `json:"wavePolicy"`
	RollbackPolicy RollbackPolicy `json:"rollbackPolicy"`
	Status         CampaignStatus `json:"status"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

type DeviceCampaignState struct {
	CampaignID     string            `json:"campaignId"`
	DeviceID       string            `json:"deviceId"`
	Region         string            `json:"region"`
	Model          string            `json:"model"`
	CurrentVersion string            `json:"currentVersion"`
	DesiredVersion string            `json:"desiredVersion"`
	State          DeviceUpdateState `json:"state"`
	RetryCount     int               `json:"retryCount"`
	LastError      string            `json:"lastError"`
	Version        int               `json:"version"`
	StartedAt      *time.Time        `json:"startedAt,omitempty"`
	CompletedAt    *time.Time        `json:"completedAt,omitempty"`
	UpdatedAt      time.Time         `json:"updatedAt"`
}

type DeviceEvent struct {
	EventID       string    `json:"eventId"`
	CorrelationID string    `json:"correlationId"`
	CampaignID    string    `json:"campaignId"`
	DeviceID      string    `json:"deviceId"`
	Region        string    `json:"region"`
	Model         string    `json:"model"`
	Attempt       int       `json:"attempt"`
	EventType     string    `json:"eventType"`
	EventTS       time.Time `json:"eventTs"`
	ErrorCode     string    `json:"errorCode,omitempty"`
	ErrorMessage  string    `json:"errorMessage,omitempty"`
	DurationMs    int64     `json:"durationMs,omitempty"`
}
