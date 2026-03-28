// Package metrics provides Prometheus metrics for the application.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// Metrics holds all Prometheus metrics for the application.
type Metrics struct {
	Registry             *prometheus.Registry
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	CreditsCreatedTotal  *prometheus.CounterVec
	CreditsApprovedTotal prometheus.Counter
	CreditsRejectedTotal prometheus.Counter
	CacheHitsTotal       prometheus.Counter
	CacheMissesTotal     prometheus.Counter
}

// New creates and registers all Prometheus metrics with a custom registry.
func New() *Metrics {
	reg := prometheus.NewRegistry()
	// Also register default Go collectors for the /metrics endpoint.
	reg.MustRegister(collectors.NewGoCollector())
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	httpReqTotal := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "credit_service",
		Name:      "http_requests_total",
		Help:      "Total number of HTTP requests by method, path, and status.",
	}, []string{"method", "path", "status"})

	httpReqDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "credit_service",
		Name:      "http_request_duration_seconds",
		Help:      "HTTP request duration in seconds.",
		Buckets:   prometheus.DefBuckets,
	}, []string{"method", "path"})

	creditsCreated := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "credit_service",
		Name:      "credits_created_total",
		Help:      "Total number of credits created by type.",
	}, []string{"type"})

	creditsApproved := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "credit_service",
		Name:      "credits_approved_total",
		Help:      "Total number of credits approved.",
	})

	creditsRejected := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "credit_service",
		Name:      "credits_rejected_total",
		Help:      "Total number of credits rejected.",
	})

	cacheHits := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "credit_service",
		Name:      "cache_hits_total",
		Help:      "Total number of cache hits.",
	})

	cacheMisses := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "credit_service",
		Name:      "cache_misses_total",
		Help:      "Total number of cache misses.",
	})

	reg.MustRegister(httpReqTotal, httpReqDuration, creditsCreated,
		creditsApproved, creditsRejected, cacheHits, cacheMisses)

	return &Metrics{
		Registry:             reg,
		HTTPRequestsTotal:    httpReqTotal,
		HTTPRequestDuration:  httpReqDuration,
		CreditsCreatedTotal:  creditsCreated,
		CreditsApprovedTotal: creditsApproved,
		CreditsRejectedTotal: creditsRejected,
		CacheHitsTotal:       cacheHits,
		CacheMissesTotal:     cacheMisses,
	}
}
