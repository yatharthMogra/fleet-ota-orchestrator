package observability

import (
	"net/http"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	rolloutRate           *prometheus.CounterVec
	updateOutcome         *prometheus.CounterVec
	updateDurationMs      *prometheus.HistogramVec
	retryCount            *prometheus.CounterVec
	dlqDepth              prometheus.Gauge
	circuitBreakTransitions *prometheus.CounterVec
	rollbackTriggers      *prometheus.CounterVec
}

func NewMetrics() *Metrics {
	m := &Metrics{
		rolloutRate: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "rollout_events_total",
			Help: "Total rollout events by campaign and region",
		}, []string{"campaign_id", "region"}),
		updateOutcome: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "device_update_outcomes_total",
			Help: "Device update outcomes by status and region",
		}, []string{"status", "region"}),
		updateDurationMs: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "device_update_duration_ms",
			Help:    "Per-device update duration in milliseconds",
			Buckets: []float64{1000, 5000, 10000, 30000, 60000, 120000, 300000, 600000, 1200000},
		}, []string{"campaign_id", "region", "model"}),
		retryCount: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "update_retry_total",
			Help: "Number of retries scheduled",
		}, []string{"campaign_id", "reason"}),
		dlqDepth: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "update_dlq_depth",
			Help: "Current DLQ depth estimate",
		}),
		circuitBreakTransitions: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "circuit_breaker_transitions_total",
			Help: "Circuit breaker transitions by region and state",
		}, []string{"region", "state"}),
		rollbackTriggers: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "rollback_triggers_total",
			Help: "Rollback trigger counters by campaign and reason",
		}, []string{"campaign_id", "reason"}),
	}

	prometheus.MustRegister(
		m.rolloutRate,
		m.updateOutcome,
		m.updateDurationMs,
		m.retryCount,
		m.dlqDepth,
		m.circuitBreakTransitions,
		m.rollbackTriggers,
	)
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.Handler()
}

func (m *Metrics) ObserveStatusEvent(campaignID, region, model, status string, durationMs int64) {
	m.rolloutRate.WithLabelValues(campaignID, region).Inc()
	m.updateOutcome.WithLabelValues(status, region).Inc()
	if durationMs > 0 {
		m.updateDurationMs.WithLabelValues(campaignID, region, model).Observe(float64(durationMs))
	}
}

func (m *Metrics) IncRetry(campaignID string, attempt int, reason string) {
	m.retryCount.WithLabelValues(campaignID, reason).Inc()
	m.dlqDepth.Set(float64(attempt))
}

func (m *Metrics) SetDLQDepth(depth int) {
	m.dlqDepth.Set(float64(depth))
}

func (m *Metrics) ObserveBreakerTransition(region, state string) {
	m.circuitBreakTransitions.WithLabelValues(region, state).Inc()
}

func (m *Metrics) ObserveRollback(campaignID, reason string) {
	m.rollbackTriggers.WithLabelValues(campaignID, reason).Inc()
}

func (m *Metrics) Healthy() map[string]string {
	return map[string]string{
		"metrics": "enabled",
		"version": strconv.Itoa(1),
	}
}
