// Package main is the entry point for the credit-service application.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/darient/credit-service/internal/config"
	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/handler"
	"github.com/darient/credit-service/internal/infrastructure/decision"
	"github.com/darient/credit-service/internal/infrastructure/event"
	infrapostgres "github.com/darient/credit-service/internal/infrastructure/postgres"
	infraredis "github.com/darient/credit-service/internal/infrastructure/redis"
	"github.com/darient/credit-service/internal/repository"
	"github.com/darient/credit-service/internal/service"
	"github.com/darient/credit-service/migrations"
	"github.com/darient/credit-service/pkg/logger"
	"github.com/darient/credit-service/pkg/metrics"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Load configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Setup structured logger.
	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	slog.SetDefault(log)

	// Connect to PostgreSQL.
	ctx := context.Background()
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.DSN())
	if err != nil {
		return fmt.Errorf("parsing database config: %w", err)
	}
	poolCfg.MaxConns = cfg.Database.MaxConns
	poolCfg.MinConns = cfg.Database.MinConns

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}
	log.Info("connected to PostgreSQL", "host", cfg.Database.Host, "db", cfg.Database.Name)

	// Run database migrations.
	if err := runMigrations(cfg.Database.DSN()); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}
	log.Info("database migrations applied")

	// Connect to Redis.
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})
	defer func() { _ = rdb.Close() }()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connecting to Redis: %w", err)
	}
	log.Info("connected to Redis", "addr", cfg.Redis.Addr)

	// Initialize infrastructure.
	redisCache := infraredis.NewRedisCache(rdb)
	locker := infraredis.NewRedisLocker(rdb)
	publisher := event.NewRedisPublisher(rdb)
	m := metrics.New()

	// Initialize raw database repositories (infrastructure layer).
	pgClientRepo := infrapostgres.NewClientRepo(pool)
	pgBankRepo := infrapostgres.NewBankRepo(pool)
	pgCreditRepo := infrapostgres.NewCreditRepo(pool)

	// Initialize cached repositories (repository layer — cache-or-DB orchestration).
	clientRepo := repository.NewCachedClientRepo(pgClientRepo, redisCache, log)
	bankRepo := repository.NewCachedBankRepo(pgBankRepo, redisCache, log)
	creditRepo := repository.NewCreditRepoWrapper(pgCreditRepo)

	// Initialize services.
	clientSvc := service.NewClientService(clientRepo, publisher, log)
	bankSvc := service.NewBankService(bankRepo, log)
	creditSvc := service.NewCreditService(creditRepo, clientRepo, bankRepo, locker, publisher, m, log)

	// Initialize decision engine and monetization.
	decisionEngine := decision.NewEngine(decision.DefaultRules(), log)
	monetization := decision.NewMonetizationService(rdb, 100)

	// Initialize handlers.
	clientHandler := handler.NewClientHandler(clientSvc)
	bankHandler := handler.NewBankHandler(bankSvc)
	creditHandler := handler.NewCreditHandler(creditSvc)
	decisionHandler := handler.NewDecisionHandler(decisionEngine, monetization, bankSvc)
	healthHandler := handler.NewHealthHandler(pool, rdb)

	// Initialize reporting pipeline.
	reporter := event.NewReporter()

	// Build router.
	router := handler.NewRouter(handler.RouterConfig{
		ClientHandler:   clientHandler,
		BankHandler:     bankHandler,
		CreditHandler:   creditHandler,
		DecisionHandler: decisionHandler,
		ReportHandler:   handler.NewReportHandler(reporter),
		HealthHandler:   healthHandler,
		Logger:          log,
		Metrics:         m,
		Redis:           rdb,
		EnablePprof:     cfg.Pprof,
	})

	// Start event consumer in background with registered handlers.
	consumerCtx, consumerCancel := context.WithCancel(ctx)
	defer consumerCancel()

	consumer := event.NewConsumer(rdb, log)
	consumer.Register(domain.EventCreditCreated, reporter.HandleCreditCreated)
	consumer.Register(domain.EventCreditApproved, reporter.HandleCreditApproved)
	consumer.Register(domain.EventCreditRejected, reporter.HandleCreditRejected)
	go consumer.Start(consumerCtx)

	// Start HTTP server.
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("server starting", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	log.Info("shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown error", "error", err)
	}

	consumerCancel()
	log.Info("server stopped")

	return nil
}

func runMigrations(dsn string) error {
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("creating migration source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		return fmt.Errorf("creating migrate instance: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("applying migrations: %w", err)
	}

	return nil
}
