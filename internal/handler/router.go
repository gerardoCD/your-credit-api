package handler

import (
	"net/http"
	"net/http/pprof"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"github.com/darient/credit-service/pkg/metrics"
	mw "github.com/darient/credit-service/pkg/middleware"

	"log/slog"
)

// RouterConfig holds all dependencies needed to build the HTTP router.
type RouterConfig struct {
	ClientHandler   *ClientHandler
	BankHandler     *BankHandler
	CreditHandler   *CreditHandler
	DecisionHandler *DecisionHandler
	ReportHandler   *ReportHandler
	HealthHandler   *HealthHandler
	Logger          *slog.Logger
	Metrics         *metrics.Metrics
	Redis           *redis.Client
	EnablePprof     bool
}

// NewRouter builds the chi router with all routes and middleware.
func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()

	// Global middleware stack.
	r.Use(mw.RequestID)
	r.Use(mw.Recovery(cfg.Logger))
	r.Use(mw.Logging(cfg.Logger))
	r.Use(mw.Metrics(cfg.Metrics))
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Timeout(60 * time.Second))

	// System endpoints (no rate limiting).
	r.Get("/health", cfg.HealthHandler.Health)
	r.Handle("/metrics", promhttp.HandlerFor(cfg.Metrics.Registry, promhttp.HandlerOpts{}))

	// pprof endpoints (dev mode only).
	if cfg.EnablePprof {
		r.Route("/debug/pprof", func(r chi.Router) {
			r.HandleFunc("/", pprof.Index)
			r.HandleFunc("/cmdline", pprof.Cmdline)
			r.HandleFunc("/profile", pprof.Profile)
			r.HandleFunc("/symbol", pprof.Symbol)
			r.HandleFunc("/trace", pprof.Trace)
			r.Handle("/goroutine", pprof.Handler("goroutine"))
			r.Handle("/heap", pprof.Handler("heap"))
			r.Handle("/allocs", pprof.Handler("allocs"))
			r.Handle("/block", pprof.Handler("block"))
			r.Handle("/mutex", pprof.Handler("mutex"))
			r.Handle("/threadcreate", pprof.Handler("threadcreate"))
		})
	}

	// API v1 routes with rate limiting.
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(mw.RateLimiter(cfg.Redis, 100, time.Minute))

		// Clients
		r.Route("/clients", func(r chi.Router) {
			r.Post("/", cfg.ClientHandler.Create)
			r.Get("/", cfg.ClientHandler.List)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", cfg.ClientHandler.GetByID)
				r.Put("/", cfg.ClientHandler.Update)
				r.Delete("/", cfg.ClientHandler.Delete)
			})
		})

		// Banks
		r.Route("/banks", func(r chi.Router) {
			r.Post("/", cfg.BankHandler.Create)
			r.Get("/", cfg.BankHandler.List)
			r.Get("/allocation", cfg.DecisionHandler.GetAllocations)
			r.Get("/{id}", cfg.BankHandler.GetByID)
		})

		// Credits
		r.Route("/credits", func(r chi.Router) {
			r.Post("/", cfg.CreditHandler.Create)
			r.Get("/", cfg.CreditHandler.List)
			r.Post("/evaluate", cfg.DecisionHandler.Evaluate)
			r.Post("/batch-process", cfg.CreditHandler.BatchProcess)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", cfg.CreditHandler.GetByID)
				r.Patch("/status", cfg.CreditHandler.UpdateStatus)
			})
		})

		// Reports
		r.Route("/reports", func(r chi.Router) {
			r.Get("/summary", cfg.ReportHandler.GetSummary)
		})
	})

	return r
}
