CREATE TABLE IF NOT EXISTS campaigns (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  desired_version TEXT NOT NULL,
  targeting_json TEXT NOT NULL,
  wave_policy_json TEXT NOT NULL,
  rollback_policy_json TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS campaign_waves (
  campaign_id TEXT NOT NULL,
  wave_number INT NOT NULL,
  percentage INT NOT NULL CHECK (percentage BETWEEN 1 AND 100),
  status TEXT NOT NULL,
  started_at TIMESTAMP,
  completed_at TIMESTAMP,
  PRIMARY KEY (campaign_id, wave_number)
);

CREATE TABLE IF NOT EXISTS device_campaign_state (
  campaign_id TEXT NOT NULL,
  device_id TEXT NOT NULL,
  region TEXT NOT NULL,
  model TEXT NOT NULL,
  current_version TEXT,
  desired_version TEXT,
  state TEXT NOT NULL,
  retry_count INT NOT NULL DEFAULT 0,
  last_error TEXT,
  version INT NOT NULL DEFAULT 1,
  started_at TIMESTAMP,
  completed_at TIMESTAMP,
  updated_at TIMESTAMP NOT NULL,
  PRIMARY KEY (campaign_id, device_id)
);

CREATE INDEX IF NOT EXISTS idx_device_campaign_state_state
  ON device_campaign_state (campaign_id, state);
