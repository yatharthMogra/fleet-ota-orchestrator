# Fleet OTA Orchestrator

Last updated: 2026-04-14

A Go microservice for safely rolling out over-the-air software updates across large device fleets (EVs, chargers, and IoT gateways) using staged waves, Kafka eventing, SQL state tracking, retries, circuit breakers, and rollback triggers.

## Problem This Project Solves

Rolling firmware updates to millions of connected devices is high-risk. A bad release can cause regional outages, device downtime, and expensive operational incidents.

This project addresses that by providing a centralized orchestrator that can:

- Launch controlled update campaigns for targeted cohorts (model, region, software version).
- Roll out progressively (canary to larger waves) with safety gates.
- Track per-device update state and campaign metadata for audit and ops visibility.
- Handle event processing reliably with idempotency, retries, and DLQ behavior.
- Detect failure spikes and contain blast radius using regional circuit breakers.
- Trigger rollback policies automatically when thresholds are breached.

## What We Built

- Campaign lifecycle APIs:
  - `POST /campaigns`
  - `GET /campaigns/{id}`
  - `POST /campaigns/{id}/start|pause|resume|abort|rollback`
  - `GET /campaigns/{id}/devices?status=...`
  - `GET /devices/{id}/update-history`
- Campaign and device update state machine with guarded transitions.
- Kafka-style event envelope and topics for command/status/retry/DLQ flows.
- Retry queue with exponential backoff + jitter and max-attempt handling.
- Regional circuit breaker controller and rollback policy checks.
- Prometheus metrics endpoint for rollout and reliability observability.
- SQL migrations for campaign core data, event audit trails, and reliability tables.

## Tech Stack

- **Language:** Go (1.22)
- **API:** Go `net/http`
- **Messaging model:** Kafka topics (`update.command`, `update.status`, `update.retry`, `update.dlq`)
- **Storage model:** SQL schema + migrations
- **Observability:** Prometheus (`/metrics`)
- **Tests:** Go `testing` package

## Architecture

```mermaid
flowchart LR
    internalTools[InternalTools] -->|"RESTCampaignActions"| orchestratorApi[OrchestratorAPI]
    orchestratorApi --> campaignEngine[CampaignEngine]
    campaignEngine --> sqlStore[SQLStore]
    campaignEngine -->|"PublishUpdateCommand"| kafkaCommand[Kafka_update_command]
    deviceAgents[DeviceAgents] -->|"ConsumeCommandExecuteUpdate"| kafkaCommand
    deviceAgents -->|"PublishStatusEvents"| kafkaStatus[Kafka_update_status]
    kafkaStatus --> eventProcessor[StatusEventProcessor]
    eventProcessor --> sqlStore
    eventProcessor --> safetyController[SafetyController]
    safetyController -->|"PauseOrRollbackActions"| campaignEngine
    eventProcessor --> retryQueue[RetryQueue]
    retryQueue -->|"ReenqueueWithBackoff"| kafkaCommand
    orchestratorApi --> metricsLayer[ObservabilityMetrics]
    eventProcessor --> metricsLayer
```

## Run Locally

### Prerequisites

- Go 1.22+

### Steps

1. Clone the repository.
2. Install dependencies:

   ```bash
   go mod tidy
   ```

3. Run tests:

   ```bash
   go test ./...
   ```

4. Start the service:

   ```bash
   go run ./cmd/orchestrator
   ```

5. Verify endpoints:
   - Health: `GET http://localhost:8080/healthz`
   - Metrics: `GET http://localhost:8080/metrics`

## Observability Signals

The service exposes key metrics for rollout health and reliability:

- Rollout event throughput.
- Success/failure counters by region/campaign.
- Update duration histogram (p50/p95/p99 derivable).
- Retry counters and DLQ depth.
- Circuit-breaker transitions.
- Rollback trigger counters.

## Repository Status

This repository currently implements a production-style foundation of a fleet update orchestrator, with clear extension points for:

- Real Kafka client integration.
- Real SQL repository implementation.
- Authentication and authorization.
- Deployment packaging and CI/CD workflows.
