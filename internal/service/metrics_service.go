package service

import (
	"sync"
	"time"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/model"
)

type MetricsService struct {
	mu       sync.RWMutex
	snapshot model.MetricsSnapshot
	cfg      *config.Config
}

func NewMetricsService(cfg *config.Config) *MetricsService {
	return &MetricsService{
		cfg: cfg,
		snapshot: model.MetricsSnapshot{
			P99Latency:      47,
			ErrorRate:       0.12,
			CallsPerMinute:  1200,
			TokensPerMinute: 3500000,
			ActiveProviders: 6,
		},
	}
}

func (s *MetricsService) GetSnapshot() *model.MetricsSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snap := s.snapshot
	return &snap
}

func (s *MetricsService) GetRealTimeMetrics() *model.RealTimeMetrics {
	snapshot := s.GetSnapshot()
	return &model.RealTimeMetrics{
		Type: "metrics",
		Data: model.MetricsData{
			Timestamp:       time.Now().UnixMilli(),
			CallsPerMinute:  snapshot.CallsPerMinute,
			P50Latency:      snapshot.P99Latency / 2, // approximate
			P99Latency:      snapshot.P99Latency,
			TokensPerMinute: snapshot.TokensPerMinute,
			ErrorRate:       snapshot.ErrorRate,
			ActiveProviders: snapshot.ActiveProviders,
		},
	}
}

func (s *MetricsService) RecordCall(latencyMs int, isError bool, tokens int) {
	// In production, this would update a sliding window
	s.mu.Lock()
	defer s.mu.Unlock()
	// Simple update for demo
	s.snapshot.P99Latency = (s.snapshot.P99Latency*9 + float64(latencyMs)) / 10
	if isError {
		s.snapshot.ErrorRate = (s.snapshot.ErrorRate*9 + 100) / 10
	} else {
		s.snapshot.ErrorRate = (s.snapshot.ErrorRate * 9) / 10
	}
}

func (s *MetricsService) PushInterval() time.Duration {
	return s.cfg.Metrics.WSPushInterval
}
