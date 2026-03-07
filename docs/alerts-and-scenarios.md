# Alerts and failure scenarios

## Initial alerts

- Regional failure spike: trigger when `device_update_outcomes_total{status="FAILED"}` exceeds 8% over rolling 15m for a region/model cohort.
- Stalled wave: trigger when no `update.started` or `update.succeeded` events are observed for 10m while campaign status is `RUNNING`.
- Retry backlog growth: trigger when `update_retry_total` increases rapidly and `update_dlq_depth` is above 100.
- Circuit breaker open: trigger on `circuit_breaker_transitions_total{state="OPEN"}` increase.
- Rollback trigger: trigger on any increase in `rollback_triggers_total`.

## Scenario validation checklist

- Failure spike opens breaker and pauses new scheduling for affected region.
- Half-open probes recover region from `OPEN` to `CLOSED` on healthy samples.
- Repeated handler failures route events to retry queue with exponential backoff.
- Retry exhaustion increments DLQ depth.
- Critical error denylist causes campaign pause and rollback trigger metric.
