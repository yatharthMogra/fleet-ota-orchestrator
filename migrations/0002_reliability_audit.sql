CREATE TABLE IF NOT EXISTS device_event_log (
  event_id TEXT PRIMARY KEY,
  correlation_id TEXT NOT NULL,
  campaign_id TEXT NOT NULL,
  device_id TEXT NOT NULL,
  region TEXT,
  model TEXT,
  attempt INT NOT NULL,
  event_type TEXT NOT NULL,
  event_ts TIMESTAMP NOT NULL,
  payload_json TEXT NOT NULL,
  ingested_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS regional_health_windows (
  region TEXT NOT NULL,
  model TEXT NOT NULL,
  window_start TIMESTAMP NOT NULL,
  window_end TIMESTAMP NOT NULL,
  total_count INT NOT NULL,
  failure_count INT NOT NULL,
  p95_update_ms BIGINT NOT NULL,
  PRIMARY KEY (region, model, window_start, window_end)
);

CREATE TABLE IF NOT EXISTS retry_queue (
  id BIGSERIAL PRIMARY KEY,
  event_id TEXT NOT NULL,
  campaign_id TEXT NOT NULL,
  device_id TEXT NOT NULL,
  attempt INT NOT NULL,
  reason TEXT NOT NULL,
  available_at TIMESTAMP NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS processed_events (
  event_id TEXT PRIMARY KEY,
  processed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS dlq_events (
  id BIGSERIAL PRIMARY KEY,
  event_id TEXT NOT NULL,
  campaign_id TEXT NOT NULL,
  device_id TEXT NOT NULL,
  reason TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
