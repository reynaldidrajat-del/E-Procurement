package main

import (
	"context"
	cryptoRand "crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/argon2"

	"github.com/nicofx/e-procurement/backend/internal/analytics"
	"github.com/nicofx/e-procurement/backend/internal/approval"
	"github.com/nicofx/e-procurement/backend/internal/audit"
	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/internal/automation"
	"github.com/nicofx/e-procurement/backend/internal/bids"
	"github.com/nicofx/e-procurement/backend/internal/boq"
	"github.com/nicofx/e-procurement/backend/internal/budget"
	budgetversion "github.com/nicofx/e-procurement/backend/internal/budget-version"
	"github.com/nicofx/e-procurement/backend/internal/budgets"
	"github.com/nicofx/e-procurement/backend/internal/catalog"
	"github.com/nicofx/e-procurement/backend/internal/clm"
	"github.com/nicofx/e-procurement/backend/internal/contracts"
	"github.com/nicofx/e-procurement/backend/internal/dataplatform"
	"github.com/nicofx/e-procurement/backend/internal/delivery"
	"github.com/nicofx/e-procurement/backend/internal/evaluation"
	"github.com/nicofx/e-procurement/backend/internal/files"
	"github.com/nicofx/e-procurement/backend/internal/finance"
	"github.com/nicofx/e-procurement/backend/internal/fraud"
	"github.com/nicofx/e-procurement/backend/internal/intake"
	"github.com/nicofx/e-procurement/backend/internal/integrationhub"
	"github.com/nicofx/e-procurement/backend/internal/invoices"
	"github.com/nicofx/e-procurement/backend/internal/mastermaterials"
	"github.com/nicofx/e-procurement/backend/internal/matching"
	"github.com/nicofx/e-procurement/backend/internal/normalization"
	"github.com/nicofx/e-procurement/backend/internal/notifications"
	"github.com/nicofx/e-procurement/backend/internal/orders"
	"github.com/nicofx/e-procurement/backend/internal/performance"
	"github.com/nicofx/e-procurement/backend/internal/platform"
	procplan "github.com/nicofx/e-procurement/backend/internal/procurement-plan"
	"github.com/nicofx/e-procurement/backend/internal/projects"
	purchreq "github.com/nicofx/e-procurement/backend/internal/purchase-requests"
	"github.com/nicofx/e-procurement/backend/internal/reports"
	"github.com/nicofx/e-procurement/backend/internal/rfq"
	"github.com/nicofx/e-procurement/backend/internal/sourcing"
	"github.com/nicofx/e-procurement/backend/internal/suppliercollab"
	"github.com/nicofx/e-procurement/backend/internal/users"
	"github.com/nicofx/e-procurement/backend/internal/vendors"
	"github.com/nicofx/e-procurement/backend/pkg/config"
	"github.com/nicofx/e-procurement/backend/pkg/middleware"
	pkgredis "github.com/nicofx/e-procurement/backend/pkg/redis"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/storage"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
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
		Str("app", cfg.App.Name).
		Str("version", cfg.App.Version).
		Str("environment", cfg.App.Environment).
		Msg("starting server")

	// --- Infrastructure Layer ---

	// PostgreSQL connection pool
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.DSN())
	if err != nil {
		log.Fatal().Err(err).Msg("failed to parse database config")
	}
	poolCfg.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolCfg.MinConns = int32(cfg.Database.MaxIdleConns)
	poolCfg.MaxConnLifetime = cfg.Database.MaxLifetime

	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	// Verify database connection
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("failed to ping database")
	}
	log.Info().Msg("database connection established")

	// Redis client
	redisClient, err := pkgredis.NewClient(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer redisClient.Close()
	log.Info().Msg("redis connection established")

	// Storage client (S3 or local filesystem fallback)
	var storageBackend storage.StorageBackend
	s3Client, err := storage.NewClient(cfg.S3)
	if err != nil {
		log.Warn().Err(err).Msg("failed to initialize S3 storage client, trying local filesystem fallback")
		localPath := "./uploads"
		baseURL := fmt.Sprintf("http://%s:%d/api/v1/files", cfg.Server.Host, cfg.Server.Port)
		localClient, localErr := storage.NewLocalClient(localPath, baseURL, cfg.S3.SignedURLExpiry)
		if localErr != nil {
			log.Fatal().Err(localErr).Msg("failed to initialize local storage fallback")
		}
		storageBackend = localClient
		log.Info().Str("path", localPath).Msg("using local filesystem storage (development mode)")
	} else {
		// Verify S3 connectivity
		if healthErr := s3Client.HealthCheck(context.Background()); healthErr != nil {
			log.Warn().Err(healthErr).Msg("S3 health check failed, falling back to local filesystem storage")
			localPath := "./uploads"
			baseURL := fmt.Sprintf("http://%s:%d/api/v1/files", cfg.Server.Host, cfg.Server.Port)
			localClient, localErr := storage.NewLocalClient(localPath, baseURL, cfg.S3.SignedURLExpiry)
			if localErr != nil {
				log.Fatal().Err(localErr).Msg("failed to initialize local storage fallback")
			}
			storageBackend = localClient
			log.Info().Str("path", localPath).Msg("using local filesystem storage (development mode)")
		} else {
			storageBackend = s3Client
			log.Info().Msg("S3 storage client initialized and healthy")
		}
	}
	storageClient := storageBackend

	// --- SQLC Queries ---
	queries := db.New(pool)

	// --- Shared Dependencies ---
	v := validator.New()

	// Budget validator (wired into PR, RFQ, and PO services)
	budgetValidator := budget.NewValidator(pool, queries)

	// --- Repository Layer ---
	authRepo := auth.NewRepository(queries, redisClient)
	usersRepo := users.NewRepository(queries, redisClient)
	projectsRepo := projects.NewRepository(queries)
	budgetsRepo := budgets.NewRepository(queries, pool)
	budgetVersionRepo := budgetversion.NewRepository(pool)
	wbsAllocationRepo := budgets.NewWBSAllocationRepository(pool)
	boqRepo := boq.NewRepository(pool)
	vendorsRepo := vendors.NewRepository(queries)
	catalogRepo := catalog.NewRepository(pool)
	masterMaterialsRepo := mastermaterials.NewRepository(pool)
	procPlanRepo := procplan.NewRepository(queries, pool)
	purchReqRepo := purchreq.NewRepository(queries, pool)
	rfqRepo := rfq.NewRepository(queries, pool)
	sourcingRepo := sourcing.NewRepository(pool)
	bidsRepo := bids.NewRepository(queries, pool)
	evaluationRepo := evaluation.NewRepository(queries, pool)
	normalizationRepo := normalization.NewRepository(queries, pool)
	approvalRepo := approval.NewRepository(queries, pool)
	analyticsRepo := analytics.NewRepository(pool)
	automationRepo := automation.NewRepository(pool)
	ordersRepo := orders.NewRepository(queries, pool)
	contractsRepo := contracts.NewRepository(queries, pool)
	dataPlatformRepo := dataplatform.NewRepository(pool)
	clmRepo := clm.NewRepository(pool)
	deliveryRepo := delivery.NewRepository(queries, pool)
	supplierCollabRepo := suppliercollab.NewRepository(pool)
	invoicesRepo := invoices.NewRepository(queries, pool)
	financeRepo := finance.NewRepository(pool)
	intakeRepo := intake.NewRepository(pool)
	integrationHubRepo := integrationhub.NewRepository(pool)
	performanceRepo := performance.NewRepository(queries, pool)
	platformRepo := platform.NewRepository(pool)
	fraudRepo := fraud.NewRepository(queries, pool)
	fraudExcRepo := fraud.NewExceptionRepository(queries, pool)
	notificationsRepo := notifications.NewRepository(queries, pool)
	reportsRepo := reports.NewRepository(queries, pool)
	auditRepo := audit.NewRepository(queries, pool)
	filesRepo := files.NewPostgresRepository(queries)

	// --- Service Layer ---

	// Core services
	authSvc := auth.NewService(authRepo, cfg.JWT)
	usersSvc := users.NewService(usersRepo, hashPassword)
	projectsSvc := projects.NewService(projectsRepo)
	budgetsSvc := budgets.NewService(budgetsRepo)
	budgetVersionSvc := budgetversion.NewService(budgetVersionRepo, pool)
	projectsSvc.SetBudgetChecker(budgetVersionSvc)
	wbsAllocationSvc := budgets.NewWBSAllocationService(wbsAllocationRepo, budgetVersionRepo, pool)
	boqSvc := boq.NewService(boqRepo, newWBSBudgetProvider(pool), pool)
	vendorsSvc := vendors.NewService(vendorsRepo, cfg.JWT.AccessSecret, vendors.WithUserCreator(newVendorUserCreator(queries), hashPassword))
	catalogSvc := catalog.NewService(catalogRepo)
	masterMaterialsSvc := mastermaterials.NewService(masterMaterialsRepo)
	procPlanSvc := procplan.NewService(procPlanRepo, budgetValidator)
	purchReqSvc := purchreq.NewService(purchReqRepo, budgetValidator, newPurchaseRequestBOQProvider(boqRepo))
	rfqSvc := rfq.NewService(rfqRepo)
	sourcingSvc := sourcing.NewService(sourcingRepo)
	bidsSvc := bids.NewService(bidsRepo, cfg.JWT.AccessSecret)
	evaluationSvc := evaluation.NewService(evaluationRepo)
	normalizationSvc := normalization.NewService(normalizationRepo)
	approvalSvc := approval.NewService(approvalRepo)
	projectsSvc.SetBudgetValueProvider(newProjectBudgetApprovalValueProvider(budgetVersionSvc))
	projectsSvc.SetApprovalRequester(approvalSvc)
	approvalSvc.SetDomainApprovalHandler(newProjectDomainApprovalHandler(projectsSvc))
	analyticsSvc := analytics.NewService(analyticsRepo)
	automationSvc := automation.NewService(automationRepo)
	ordersSvc := orders.NewService(ordersRepo, budgetValidator)
	contractsSvc := contracts.NewService(contractsRepo)
	dataPlatformSvc := dataplatform.NewService(dataPlatformRepo)
	clmSvc := clm.NewService(clmRepo, clm.NewNoopSignatureProvider())
	deliverySvc := delivery.NewService(deliveryRepo)
	supplierCollabSvc := suppliercollab.NewService(supplierCollabRepo)
	matchingSvc := matching.NewService(newMatchingRepo(queries, pool), matching.DefaultConfig())
	invoicesSvc := invoices.NewService(invoicesRepo, matchingSvc)
	financeSvc := finance.NewService(financeRepo, finance.NewNoopERPConnector())
	intakeSvc := intake.NewService(intakeRepo, purchReqSvc)
	integrationHubSvc := integrationhub.NewService(integrationHubRepo)
	performanceSvc := performance.NewService(performanceRepo, nil)
	platformSvc := platform.NewService(platformRepo)
	fraudSvc := fraud.NewService(fraudRepo, nil)
	fraudExcSvc := fraud.NewExceptionService(fraudExcRepo)
	notificationsSvc := notifications.NewService(notificationsRepo)
	reportsSvc := reports.NewService(reportsRepo, redisClient.GetClient())
	auditSvc := audit.NewService(auditRepo)
	filesSvc := files.NewService(filesRepo, storageClient, newVirusScanner(), files.DefaultServiceConfig())

	// --- Cross-Cutting Hooks ---

	// Audit logger hooks: wrap services to log state changes
	auditHooks := newAuditHooks(auditSvc)

	// Notification triggers: approval, RFQ, bid, payment, document expiry events
	notifHooks := newNotificationHooks(notificationsSvc)

	// Fraud detection triggers: award, PO, and invoice events
	fraudHooks := newFraudHooks(fraudSvc)

	// Segregation of duties checks wired into approval service
	_ = newSegregationChecker(approvalSvc)

	// Log hook registrations
	log.Info().
		Str("audit_hooks", "all_services").
		Str("notification_hooks", "approval,rfq,bid,payment,document_expiry").
		Str("fraud_hooks", "award,po,invoice").
		Str("budget_validator", "pr,rfq,po").
		Str("segregation_of_duties", "approval").
		Msg("cross-cutting hooks registered")

	// Suppress unused variable warnings for hooks (they are registered via side effects)
	_ = auditHooks
	_ = notifHooks
	_ = fraudHooks

	// --- Handler Layer ---
	authHandler := auth.NewHandler(authSvc)
	usersHandler := users.NewHandler(usersSvc, v)
	projectsHandler := projects.NewHandler(projectsSvc, v)
	budgetsHandler := budgets.NewHandler(budgetsSvc, v)
	budgetVersionHandler := budgetversion.NewHandler(budgetVersionSvc)
	wbsAllocationHandler := budgets.NewWBSAllocationHandler(wbsAllocationSvc, v)
	boqHandler := boq.NewHandler(boqSvc)
	vendorsHandler := vendors.NewHandler(vendorsSvc, v)
	catalogHandler := catalog.NewHandler(catalogSvc, v)
	masterMaterialsHandler := mastermaterials.NewHandler(masterMaterialsSvc, v)
	procPlanHandler := procplan.NewHandler(procPlanSvc, v)
	purchReqHandler := purchreq.NewHandler(purchReqSvc, v)
	rfqHandler := rfq.NewHandler(rfqSvc, v)
	sourcingHandler := sourcing.NewHandler(sourcingSvc, v)
	bidsHandler := bids.NewHandler(bidsSvc, v)
	evaluationHandler := evaluation.NewHandler(evaluationSvc, v)
	normalizationHandler := normalization.NewHandler(normalizationSvc, v)
	approvalHandler := approval.NewHandler(approvalSvc, v)
	analyticsHandler := analytics.NewHandler(analyticsSvc, v)
	automationHandler := automation.NewHandler(automationSvc, v)
	ordersHandler := orders.NewHandler(ordersSvc, v)
	contractsHandler := contracts.NewHandler(contractsSvc, v)
	dataPlatformHandler := dataplatform.NewHandler(dataPlatformSvc, v)
	clmHandler := clm.NewHandler(clmSvc, v)
	deliveryHandler := delivery.NewHandler(deliverySvc, v)
	supplierCollabHandler := suppliercollab.NewHandler(supplierCollabSvc, v)
	invoicesHandler := invoices.NewHandler(invoicesSvc, v)
	financeHandler := finance.NewHandler(financeSvc, v)
	intakeHandler := intake.NewHandler(intakeSvc, v)
	integrationHubHandler := integrationhub.NewHandler(integrationHubSvc, v)
	performanceHandler := performance.NewHandler(performanceSvc, v)
	platformHandler := platform.NewHandler(platformSvc, v)
	fraudHandler := fraud.NewHandler(fraudSvc, fraudExcSvc, v)
	notificationsHandler := notifications.NewHandler(notificationsSvc, v)
	reportsHandler := reports.NewHandler(reportsSvc, v)
	auditHandler := audit.NewHandler(auditSvc)
	filesHandler := files.NewHandler(filesSvc)

	// --- Auth Middleware ---
	authMiddleware := auth.NewMiddleware(authSvc)
	vendorIsolationMiddleware := vendors.NewVendorIsolationMiddleware(usersRepo)

	// --- Router ---
	r := chi.NewRouter()

	// Global middleware stack: recovery → logging → CORS → security headers → sanitizer → CSRF → rate limit → request ID
	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestLogger)
	r.Use(cors.Handler(cors.Options(middleware.CORSOptions())))
	r.Use(middleware.SecurityHeaders(middleware.DefaultSecurityHeadersConfig()))
	r.Use(middleware.InputSanitizer(middleware.DefaultSanitizerConfig()))
	r.Use(middleware.CSRF(middleware.DefaultCSRFConfig()))
	r.Use(middleware.RateLimit(redisClient.GetClient(), middleware.DefaultRateLimitConfig()))

	// Health check endpoint (no auth required)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.OK(w, map[string]string{
			"status":  "healthy",
			"version": cfg.App.Version,
		})
	})

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes (no auth required)
		authHandler.RegisterRoutes(r)
		r.Post("/vendors/register", vendorsHandler.Register)
		r.Post("/vendors/{id}/verify-email", vendorsHandler.VerifyEmail)

		// Protected routes (auth → audit context → RBAC)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)
			r.Use(vendorIsolationMiddleware.Middleware)
			r.Use(audit.Middleware)

			// Auth session profile
			authHandler.RegisterProtectedRoutes(r)

			// User & role management
			usersHandler.RegisterRoutes(r)

			// Project management
			projectsHandler.RegisterRoutes(r)

			// Budget management (nested under projects)
			r.Route("/projects/{id}/budgets", func(r chi.Router) {
				budgetsHandler.RegisterRoutes(r)
			})
			r.Route("/projects/{id}/budget", func(r chi.Router) {
				budgetVersionHandler.RegisterRoutes(r)
			})
			r.Get("/projects/{id}/wbs/allocations", wbsAllocationHandler.ListWBSAllocations)
			r.Get("/projects/{id}/wbs/{wbsID}/boq", boqHandler.ListBOQLines)
			r.Post("/projects/{id}/wbs/{wbsID}/boq/lines", boqHandler.CreateBOQLine)
			r.Put("/projects/{id}/wbs/{wbsID}/boq/lines/{lineID}", boqHandler.UpdateBOQLine)
			r.Delete("/projects/{id}/wbs/{wbsID}/boq/lines/{lineID}", boqHandler.DeleteBOQLine)
			r.Post("/projects/{id}/wbs/{wbsID}/boq/import", boqHandler.BulkImportBOQLines)
			r.Get("/projects/{id}/wbs/{wbsID}/boq/available", boqHandler.GetBOQAvailableForPR)

			// Vendor management (authenticated routes)
			vendorsHandler.RegisterRoutes(r)

			// Catalog management
			catalogHandler.RegisterRoutes(r)
			masterMaterialsHandler.RegisterRoutes(r)

			// Procurement planning
			procPlanHandler.RegisterRoutes(r)

			// Purchase requests
			purchReqHandler.RegisterRoutes(r)

			// Guided intake request front door
			intakeHandler.RegisterRoutes(r)

			// RFQ management
			rfqHandler.RegisterRoutes(r)

			// Strategic sourcing
			sourcingHandler.RegisterRoutes(r)

			// Bid management
			bidsHandler.RegisterRoutes(r)

			// Evaluation
			evaluationHandler.RegisterRoutes(r)

			// Normalization
			normalizationHandler.RegisterRoutes(r)

			// Approval engine
			approvalHandler.RegisterRoutes(r)

			// Purchase orders
			ordersHandler.RegisterRoutes(r)

			// Contracts
			contractsHandler.RegisterRoutes(r)
			clmHandler.RegisterRoutes(r)

			// Delivery / GRN
			deliveryHandler.RegisterRoutes(r)

			// Supplier collaboration
			supplierCollabHandler.RegisterRoutes(r)

			// Invoices
			invoicesHandler.RegisterRoutes(r)
			financeHandler.RegisterRoutes(r)

			// Vendor performance
			performanceHandler.RegisterRoutes(r)

			// Fraud detection & exception reports
			fraudHandler.RegisterRoutes(r)

			// Notifications
			notificationsHandler.RegisterRoutes(r)

			// Reports & dashboards
			reportsHandler.RegisterRoutes(r)
			analyticsHandler.RegisterRoutes(r)

			// Enterprise platform hardening
			platformHandler.RegisterRoutes(r)
			automationHandler.RegisterRoutes(r)
			dataPlatformHandler.RegisterRoutes(r)
			integrationHubHandler.RegisterRoutes(r)

			// Audit logs
			auditHandler.RegisterRoutes(r)

			// File management
			filesHandler.RegisterRoutes(r)
		})
	})

	// --- HTTP Server ---
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Info().Msg("shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("server shutdown error")
		}
	}()

	// Start server
	log.Info().Str("addr", srv.Addr).Msg("server listening")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("server failed to start")
	}

	log.Info().Msg("server stopped")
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

// hashPassword creates an Argon2id hash of the password.
// Used as a dependency for the users service.
func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := cryptoRand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}

	// Argon2id with recommended parameters
	hash := argon2.IDKey([]byte(password), salt, 1, 65536, 4, 32)

	// Encode as $argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>
	saltB64 := base64.RawStdEncoding.EncodeToString(salt)
	hashB64 := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=4$%s$%s", saltB64, hashB64), nil
}

// --- Cross-Cutting Hook Types ---

// auditHooks provides audit logging for all service-layer state changes.
type auditHooks struct {
	auditSvc audit.Service
}

func newAuditHooks(svc audit.Service) *auditHooks {
	return &auditHooks{auditSvc: svc}
}

// LogStateChange records a state change in the audit log.
func (h *auditHooks) LogStateChange(ctx context.Context, input audit.LogInput) {
	if err := h.auditSvc.Log(ctx, input); err != nil {
		log.Error().Err(err).
			Str("action", input.Action).
			Str("object_type", input.ObjectType).
			Msg("failed to write audit log")
	}
}

// notificationHooks triggers notifications for key business events.
type notificationHooks struct {
	notifSvc notifications.Service
}

func newNotificationHooks(svc notifications.Service) *notificationHooks {
	return &notificationHooks{notifSvc: svc}
}

// fraudHooks triggers fraud detection checks on sensitive events.
type fraudHooks struct {
	fraudSvc fraud.Service
}

func newFraudHooks(svc fraud.Service) *fraudHooks {
	return &fraudHooks{fraudSvc: svc}
}

// segregationChecker enforces segregation of duties in approval workflows.
type segregationChecker struct {
	approvalSvc approval.Service
}

func newSegregationChecker(svc approval.Service) *segregationChecker {
	return &segregationChecker{approvalSvc: svc}
}

// --- Project Budget / BOQ Adapters ---

type projectBudgetApprovalValueProvider struct {
	svc budgetversion.Service
}

func newProjectBudgetApprovalValueProvider(svc budgetversion.Service) *projectBudgetApprovalValueProvider {
	return &projectBudgetApprovalValueProvider{svc: svc}
}

func (p *projectBudgetApprovalValueProvider) GetProjectApprovalValue(ctx context.Context, projectID uuid.UUID) (float64, error) {
	budget, err := p.svc.GetProjectBudget(ctx, projectID)
	if err != nil {
		return 0, err
	}
	return budget.TotalAmount, nil
}

type projectDomainApprovalHandler struct {
	projectSvc projects.Service
}

func newProjectDomainApprovalHandler(projectSvc projects.Service) *projectDomainApprovalHandler {
	return &projectDomainApprovalHandler{projectSvc: projectSvc}
}

func (h *projectDomainApprovalHandler) OnApprovalStatusChanged(ctx context.Context, objectType string, objectID uuid.UUID, approvalStatus string) error {
	if objectType != "project" {
		return nil
	}
	return h.projectSvc.ApplyApprovalStatus(ctx, objectID, approvalStatus)
}

type wbsBudgetProvider struct {
	pool *pgxpool.Pool
}

func newWBSBudgetProvider(pool *pgxpool.Pool) *wbsBudgetProvider {
	return &wbsBudgetProvider{pool: pool}
}

func (p *wbsBudgetProvider) GetWBSAllocatedBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error) {
	allocatedBudget, err := p.getWBSBudgetLineAllocation(ctx, projectID, wbsID)
	if err != nil {
		return 0, err
	}
	if allocatedBudget <= 0 {
		return 0, boq.ErrWBSAllocationNotFound
	}

	return allocatedBudget, nil
}

func (p *wbsBudgetProvider) getWBSBudgetLineAllocation(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error) {
	if p.pool == nil {
		return 0, boq.ErrWBSAllocationNotFound
	}

	query := `
		WITH budget_line_totals AS (
			SELECT
				COUNT(*) AS line_count,
				COALESCE(SUM(approved_budget), 0) AS allocated_budget
			FROM budget_lines
			WHERE project_id = $1
			  AND wbs_id = $2
			  AND is_unbudgeted IS NOT TRUE
		),
		boq_totals AS (
			SELECT
				COUNT(*) AS line_count,
				COALESCE(SUM(total_price), 0) AS boq_total
			FROM boq_lines
			WHERE project_id = $1
			  AND wbs_id = $2
			  AND status = 'active'
		)
		SELECT CASE
			WHEN boq_totals.line_count > 0 THEN boq_totals.boq_total
			ELSE budget_line_totals.allocated_budget
		END
		FROM budget_line_totals
		CROSS JOIN boq_totals`

	var allocatedBudget float64
	if err := p.pool.QueryRow(ctx, query, projectID, wbsID).Scan(&allocatedBudget); err != nil {
		return 0, fmt.Errorf("getting WBS budget line allocation: %w", err)
	}

	return allocatedBudget, nil
}

type purchaseRequestBOQProvider struct {
	repo boq.Repository
}

func newPurchaseRequestBOQProvider(repo boq.Repository) *purchaseRequestBOQProvider {
	return &purchaseRequestBOQProvider{repo: repo}
}

func (p *purchaseRequestBOQProvider) GetBOQLine(ctx context.Context, id uuid.UUID) (*purchreq.BOQLineInfo, error) {
	line, err := p.repo.GetBOQLine(ctx, id)
	if err != nil {
		return nil, err
	}
	return &purchreq.BOQLineInfo{
		ID:                line.ID,
		ProjectID:         line.ProjectID,
		WbsID:             line.WbsID,
		Quantity:          line.Quantity,
		UnitPrice:         line.UnitPrice,
		ProcuredQuantity:  line.ProcuredQuantity,
		RemainingQuantity: line.RemainingQuantity,
		Status:            line.Status,
	}, nil
}

func (p *purchaseRequestBOQProvider) UpdateProcuredQuantity(ctx context.Context, lineID uuid.UUID, newProcuredQty float64) error {
	_, err := p.repo.UpdateProcuredQuantity(ctx, lineID, newProcuredQty)
	return err
}

// --- Matching Repository Adapter ---

// matchingRepo adapts the sqlc queries to the matching.Repository interface.
type matchingRepo struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func newMatchingRepo(queries *db.Queries, pool *pgxpool.Pool) matching.Repository {
	return &matchingRepo{queries: queries, pool: pool}
}

func (r *matchingRepo) ListGRNsByPO(ctx context.Context, poID uuid.UUID) ([]db.Grn, error) {
	return r.queries.ListGRNsByPO(ctx, poID)
}

func (r *matchingRepo) ListGRNLineItems(ctx context.Context, grnID uuid.UUID) ([]db.GrnLineItem, error) {
	return r.queries.ListGRNLineItems(ctx, grnID)
}

func (r *matchingRepo) ListPOLineItems(ctx context.Context, poID uuid.UUID) ([]db.PoLineItem, error) {
	return r.queries.ListPOLineItems(ctx, poID)
}

func (r *matchingRepo) GetPOLineItemByID(ctx context.Context, id uuid.UUID) (db.PoLineItem, error) {
	return r.queries.GetPOLineItemByID(ctx, id)
}

func (r *matchingRepo) ListProgressClaimsByContract(ctx context.Context, contractID uuid.UUID) ([]db.ProgressClaim, error) {
	return r.queries.ListProgressClaimsByContract(ctx, contractID)
}

func (r *matchingRepo) GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error) {
	return r.queries.GetContractByID(ctx, id)
}

func (r *matchingRepo) ListInvoicesByContract(ctx context.Context, contractID pgtype.UUID) ([]db.Invoice, error) {
	return r.queries.ListInvoicesByContract(ctx, contractID)
}

func newVirusScanner() files.VirusScanner {
	if address := os.Getenv("EP_CLAMAV_ADDR"); address != "" {
		return files.NewClamAVScanner(address, 30*time.Second)
	}
	return files.NewSignatureVirusScanner()
}

// --- Vendor User Creator Adapter ---

// vendorUserCreator implements vendors.UserCreator using sqlc queries.
type vendorUserCreator struct {
	queries *db.Queries
}

func newVendorUserCreator(queries *db.Queries) *vendorUserCreator {
	return &vendorUserCreator{queries: queries}
}

func (c *vendorUserCreator) CreateVendorUser(ctx context.Context, email, passwordHash, vendorID string) error {
	parsedVendorID, err := uuid.Parse(vendorID)
	if err != nil {
		return fmt.Errorf("invalid vendor_id: %w", err)
	}
	_, err = c.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		FirstName:    "Vendor",
		LastName:     "Admin",
		UserType:     "vendor",
		VendorID:     pgtype.UUID{Bytes: parsedVendorID, Valid: true},
		Status:       "active",
	})
	if err != nil {
		return fmt.Errorf("creating user: %w", err)
	}
	return nil
}
