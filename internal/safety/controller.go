package safety

import (
	"sync"
	"time"

	"tesla-1/internal/config"
)

type BreakerState string

const (
	BreakerClosed   BreakerState = "CLOSED"
	BreakerOpen     BreakerState = "OPEN"
	BreakerHalfOpen BreakerState = "HALF_OPEN"
)

type RegionStats struct {
	Samples      int
	Failures     int
	LastOpenedAt time.Time
	State        BreakerState
}

type Controller struct {
	cfg   config.SafetyConfig
	mu    sync.RWMutex
	stats map[string]*RegionStats
}

func NewController(cfg config.SafetyConfig) *Controller {
	return &Controller{
		cfg:   cfg,
		stats: make(map[string]*RegionStats),
	}
}

func (c *Controller) Observe(region string, success bool) BreakerState {
	c.mu.Lock()
	defer c.mu.Unlock()

	rs, ok := c.stats[region]
	if !ok {
		rs = &RegionStats{State: BreakerClosed}
		c.stats[region] = rs
	}

	rs.Samples++
	if !success {
		rs.Failures++
	}

	failRate := float64(rs.Failures) / float64(max(rs.Samples, 1))
	if rs.Samples >= c.cfg.RegionalSampleSize && failRate >= c.cfg.RegionalFailureThreshold {
		rs.State = BreakerOpen
		rs.LastOpenedAt = time.Now().UTC()
	}

	if rs.State == BreakerOpen && time.Since(rs.LastOpenedAt) >= c.cfg.HalfOpenCooldown {
		rs.State = BreakerHalfOpen
		rs.Samples = 0
		rs.Failures = 0
	}

	if rs.State == BreakerHalfOpen && rs.Samples >= 20 {
		probeFailRate := float64(rs.Failures) / float64(max(rs.Samples, 1))
		if probeFailRate < c.cfg.RegionalFailureThreshold {
			rs.State = BreakerClosed
			rs.Samples = 0
			rs.Failures = 0
		} else {
			rs.State = BreakerOpen
			rs.LastOpenedAt = time.Now().UTC()
		}
	}

	return rs.State
}

func (c *Controller) IsRegionBlocked(region string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	rs, ok := c.stats[region]
	if !ok {
		return false
	}
	return rs.State == BreakerOpen
}

func (c *Controller) ShouldRollback(criticalFailureRate float64, denylist []string, failures, total int, criticalCode string) bool {
	if total == 0 {
		return false
	}
	failRate := float64(failures) / float64(total)
	if failRate >= criticalFailureRate {
		return true
	}
	for _, code := range denylist {
		if code == criticalCode {
			return true
		}
	}
	return false
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
