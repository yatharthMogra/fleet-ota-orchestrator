package config

import (
	"os"
	"strconv"
	"time"
)

type SafetyConfig struct {
	RegionalFailureThreshold float64
	RegionalSampleSize       int
	HalfOpenCooldown         time.Duration
	CriticalFailureRate      float64
	MaxP95UpdateDuration     time.Duration
}

type Config struct {
	HTTPAddr string
	Safety   SafetyConfig
}

func Load() Config {
	return Config{
		HTTPAddr: getEnv("HTTP_ADDR", ":8080"),
		Safety: SafetyConfig{
			RegionalFailureThreshold: getEnvFloat("REGIONAL_FAILURE_THRESHOLD", 0.08),
			RegionalSampleSize:       getEnvInt("REGIONAL_SAMPLE_SIZE", 500),
			HalfOpenCooldown:         getEnvDuration("HALF_OPEN_COOLDOWN", 15*time.Minute),
			CriticalFailureRate:      getEnvFloat("CRITICAL_FAILURE_RATE", 0.05),
			MaxP95UpdateDuration:     getEnvDuration("MAX_P95_UPDATE_DURATION", 20*time.Minute),
		},
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvFloat(key string, fallback float64) float64 {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
