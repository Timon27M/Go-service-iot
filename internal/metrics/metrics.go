package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RPS = promauto.NewCounter(prometheus.CounterOpts{
		Name: "go_service_rps_total",
		Help: "Total number of processed metric events",
	})
	AnomalyTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "go_service_anomaly_total",
		Help: "Total number of detected anomalies",
	})
	AnomalyRate = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "go_service_anomaly_rate",
		Help: "Current anomaly rate (anomalies / window size)",
	})
	RequestDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "go_service_request_duration_seconds",
		Help:    "HTTP request duration in seconds",
		Buckets: prometheus.DefBuckets,
	})
	CacheHits = promauto.NewCounter(prometheus.CounterOpts{
		Name: "go_service_cache_hits_total",
		Help: "Total cache hits",
	})
	CacheMisses = promauto.NewCounter(prometheus.CounterOpts{
		Name: "go_service_cache_misses_total",
		Help: "Total cache misses",
	})
);