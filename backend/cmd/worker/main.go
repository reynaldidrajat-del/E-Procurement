package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/fraud"
	"github.com/nicofx/e-procurement/backend/internal/notifications"
	"github.com/nicofx/e-procurement/backend/internal/worker"
	"github.com/nicofx/e-procurement/backend/pkg/config"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Setup logger
	setupLogger(cfg.App.LogLevel, cfg.App.Environment)

	log.Info().
		Str("app", cfg.App.Name+" Worker").
		Str("version", cfg.App.Version).
		Msg("starting background worker")

	// Connect to database
	dbPool, err := connectDB(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer dbPool.Close()

	// Setup Redis connection for asynq
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	// Initialize services for handlers
	queries := db.New(dbPool)

	notifRepo := notifications.NewRepository(queries, dbPool)
	notifService := notifications.NewService(notifRepo)

	fraudRepo := fraud.NewRepository(queries, dbPool)
	fraudService := fraud.NewService(fraudRepo, nil)

	handlers := &worker.Handlers{
		DB:                  dbPool,
		NotificationService: notifService,
		FraudService:        fraudService,
		EmailSender:         worker.NewEmailSenderFromEnv(),
	}

	// Create asynq server with queue priorities
	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"notifications": 6, // highest priority
			"default":       3,
			"exports":       1, // lowest priority
		},
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			log.Error().
				Err(err).
				Str("task_type", task.Type()).
				Msg("task processing failed")
		}),
		Logger: &zerologAdapter{},
	})

	// Register task handlers
	mux := asynq.NewServeMux()
	mux.HandleFunc(worker.TypeNotificationEmail, handlers.HandleNotificationEmail)
	mux.HandleFunc(worker.TypeFraudDetection, handlers.HandleFraudDetection)
	mux.HandleFunc(worker.TypeReportExport, handlers.HandleReportExport)
	mux.HandleFunc(worker.TypeDocumentExpiryCheck, handlers.HandleDocumentExpiryCheck)
	mux.HandleFunc(worker.TypeApprovalSLACheck, handlers.HandleApprovalSLACheck)
	mux.HandleFunc(worker.TypePerformanceReviewRemind, handlers.HandlePerformanceReviewRemind)

	// Setup periodic scheduler for scheduled jobs
	scheduler := asynq.NewScheduler(redisOpt, &asynq.SchedulerOpts{
		Logger: &zerologAdapter{},
	})

	// Fraud detection: run every 6 hours
	fraudTask, _ := worker.NewFraudDetectionTask()
	if _, err := scheduler.Register("0 */6 * * *", fraudTask); err != nil {
		log.Fatal().Err(err).Msg("failed to register fraud detection schedule")
	}

	// Document expiry check: run daily at 8:00 AM
	docExpiryTask, _ := worker.NewDocumentExpiryCheckTask()
	if _, err := scheduler.Register("0 8 * * *", docExpiryTask); err != nil {
		log.Fatal().Err(err).Msg("failed to register document expiry schedule")
	}

	// Approval SLA check: run every 30 minutes
	slaTask, _ := worker.NewApprovalSLACheckTask()
	if _, err := scheduler.Register("*/30 * * * *", slaTask); err != nil {
		log.Fatal().Err(err).Msg("failed to register approval SLA schedule")
	}

	// Performance review reminder: run daily at 9:00 AM
	perfTask, _ := worker.NewPerformanceReviewRemindTask()
	if _, err := scheduler.Register("0 9 * * *", perfTask); err != nil {
		log.Fatal().Err(err).Msg("failed to register performance review schedule")
	}

	// Start scheduler in background
	go func() {
		if err := scheduler.Run(); err != nil {
			log.Error().Err(err).Msg("scheduler error")
		}
	}()

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Info().Msg("shutting down worker...")
		srv.Shutdown()
		scheduler.Shutdown()
	}()

	// Start processing tasks
	log.Info().Msg("worker listening for tasks")
	if err := srv.Run(mux); err != nil {
		log.Fatal().Err(err).Msg("worker failed to start")
	}

	log.Info().Msg("worker stopped")
}

// connectDB creates a PostgreSQL connection pool.
func connectDB(cfg *config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("parsing database config: %w", err)
	}
	poolCfg.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolCfg.MinConns = int32(cfg.Database.MaxIdleConns)
	poolCfg.MaxConnLifetime = cfg.Database.MaxLifetime

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("creating connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	log.Info().Str("dsn", cfg.Database.Host).Msg("connected to database")
	return pool, nil
}

func setupLogger(level, environment string) {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.DebugLevel
	}
	zerolog.SetGlobalLevel(lvl)

	if environment == "development" {
		log.Logger = zerolog.New(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}).With().Timestamp().Caller().Logger()
	} else {
		log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
	}
}

// zerologAdapter adapts zerolog to asynq's logger interface.
type zerologAdapter struct{}

func (l *zerologAdapter) Debug(args ...interface{}) {
	log.Debug().Msgf("%v", args)
}

func (l *zerologAdapter) Info(args ...interface{}) {
	log.Info().Msgf("%v", args)
}

func (l *zerologAdapter) Warn(args ...interface{}) {
	log.Warn().Msgf("%v", args)
}

func (l *zerologAdapter) Error(args ...interface{}) {
	log.Error().Msgf("%v", args)
}

func (l *zerologAdapter) Fatal(args ...interface{}) {
	log.Fatal().Msgf("%v", args)
}
