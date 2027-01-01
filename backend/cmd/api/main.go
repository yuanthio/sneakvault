package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yuanthio/sneakvault/backend/docs"
	cataloghandler "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/handler"
	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	couponhandler "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/handler"
	couponrepo "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/repository"
	couponservice "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/service"
	memberhandler "github.com/yuanthio/sneakvault/backend/internal/modules/member/handler"
	memberrepo "github.com/yuanthio/sneakvault/backend/internal/modules/member/repository"
	memberservice "github.com/yuanthio/sneakvault/backend/internal/modules/member/service"
	notificationhandler "github.com/yuanthio/sneakvault/backend/internal/modules/notification/handler"
	notificationrepo "github.com/yuanthio/sneakvault/backend/internal/modules/notification/repository"
	notificationservice "github.com/yuanthio/sneakvault/backend/internal/modules/notification/service"
	orderhandler "github.com/yuanthio/sneakvault/backend/internal/modules/order/handler"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	orderservice "github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	paymenthandler "github.com/yuanthio/sneakvault/backend/internal/modules/payment/handler"
	paymentservice "github.com/yuanthio/sneakvault/backend/internal/modules/payment/service"
	reviewhandler "github.com/yuanthio/sneakvault/backend/internal/modules/review/handler"
	reviewrepo "github.com/yuanthio/sneakvault/backend/internal/modules/review/repository"
	reviewservice "github.com/yuanthio/sneakvault/backend/internal/modules/review/service"
	wishlisthandler "github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/handler"
	wishlistrepo "github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/repository"
	wishlistservice "github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
	"github.com/yuanthio/sneakvault/backend/internal/platform/mail"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	minioplatform "github.com/yuanthio/sneakvault/backend/internal/platform/minio"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/logging"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// @title SneakVault API
// @version 0.23.0
// @description Footwear e-commerce API (catalog, checkout, Midtrans, wishlist, admin, member account, order fulfillment, in-app notifications, payment reconciliation, password recovery, product reviews, shipping rates, coupons, admin reports, catalog descriptions, order preview photos, order status email, returns, and refunds).
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logging.New(cfg.App.Env)
	trustedProxies, err := middleware.NewTrustedProxies(cfg.App.TrustedProxies, log)
	if err != nil {
		log.Fatal().Err(err).Msg("invalid TRUSTED_PROXIES")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	trustedProxies.Watch(ctx)

	migrationsPath := os.Getenv("MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = filepath.Join("migrations")
	}
	if err := postgres.RunMigrations(cfg.Postgres.DSN, migrationsPath); err != nil {
		log.Fatal().Err(err).Msg("database migration failed")
	}
	log.Info().Msg("database migrations applied")

	pg, err := postgres.New(ctx, cfg.Postgres.DSN)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres connection failed")
	}
	defer pg.Close()

	rdb, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("redis connection failed")
	}
	defer func() { _ = rdb.Close() }()

	objectStore, err := minioplatform.New(ctx, cfg.MinIO)
	if err != nil {
		log.Fatal().Err(err).Msg("object storage connection failed")
	}

	paymentGateway := midtrans.New(cfg.Midtrans)

	userRepo := memberrepo.NewUserRepository(pg)
	addressRepo := memberrepo.NewAddressRepository(pg)
	resetRepo := memberrepo.NewPasswordResetRepository(pg)
	mailer := mail.NewSMTPMailer(cfg.SMTP)
	authService := memberservice.NewAuthService(userRepo, rdb, cfg.JWT, log)
	resetService := memberservice.NewPasswordResetService(userRepo, resetRepo, pg, mailer, cfg.App.FrontendURL, log)
	addressService := memberservice.NewAddressService(addressRepo, pg)
	authHandler := memberhandler.NewAuthHandler(authService, resetService)
	addressHandler := memberhandler.NewAddressHandler(addressService)
	tokenVersions := memberrepo.NewTokenVersionReader(userRepo)

	catalogRepository := catalogrepo.NewCatalogRepository(pg)
	catalogService := catalogservice.NewCatalogService(catalogRepository, rdb, log)
	catalogHTTPHandler := cataloghandler.NewCatalogHandler(catalogService)

	notificationRepository := notificationrepo.NewNotificationRepository(pg)
	notificationService := notificationservice.NewNotificationService(notificationRepository)
	notificationHTTPHandler := notificationhandler.NewNotificationHandler(notificationService)

	orderRepository := orderrepo.NewOrderRepository(pg)
	orderEmailRepository := orderrepo.NewOrderEmailRepository(pg)
	orderEmailService := orderservice.NewOrderStatusEmailService(
		orderRepository,
		userRepo,
		orderEmailRepository,
		mailer,
		cfg.App.FrontendURL,
		log,
	)
	shippingRateRepository := orderrepo.NewShippingRateRepository(pg)
	couponRepository := couponrepo.NewCouponRepository(pg)
	couponService := couponservice.NewCouponService(couponRepository)
	couponHTTPHandler := couponhandler.NewCouponHandler(couponService)
	notificationService.SetRecovery(orderrepo.NewMemberOrderReader(orderRepository), log)
	paymentService := paymentservice.NewPaymentService(
		paymentGateway,
		paymentGateway,
		orderRepository,
		catalogService,
		pg,
		log,
	)
	paymentService.SetNotifier(notificationService)
	paymentService.SetOrderMailer(orderEmailService)
	paymentService.SetLocker(rdb)
	paymentService.SetCoupons(couponService)
	orderService := orderservice.NewOrderService(
		orderRepository,
		addressRepo,
		userRepo,
		catalogService,
		catalogService,
		catalogService,
		paymentService,
		shippingRateRepository,
		pg,
		log,
	)
	orderService.SetNotifier(notificationService)
	orderService.SetOrderMailer(orderEmailService)
	orderService.SetCoupons(couponService)
	returnRepository := orderrepo.NewReturnRepository(pg)
	orderService.SetReturns(returnRepository)
	returnService := orderservice.NewReturnService(
		orderRepository,
		returnRepository,
		catalogService,
		catalogService,
		paymentGateway,
		pg,
		log,
	)
	returnService.SetLocker(rdb)
	paymentService.SetRefundNotifications(returnService)
	orderHTTPHandler := orderhandler.NewOrderHandler(orderService)
	returnHTTPHandler := orderhandler.NewReturnHandler(returnService)
	shippingRateService := orderservice.NewShippingRateService(shippingRateRepository, pg)
	shippingHTTPHandler := orderhandler.NewShippingHandler(orderService, shippingRateService)
	paymentHTTPHandler := paymenthandler.NewPaymentHandler(paymentService)

	go runPendingPaymentReconciliation(ctx, paymentService, log)
	go runProcessingRefundReconciliation(ctx, returnService, log)

	adminCatalogService := catalogservice.NewAdminCatalogService(catalogRepository, catalogService, objectStore, log)
	adminCatalogHandler := cataloghandler.NewAdminCatalogHandler(adminCatalogService)

	wishlistRepository := wishlistrepo.NewWishlistRepository(pg)
	wishlistSvc := wishlistservice.NewWishlistService(wishlistRepository)
	wishlistHTTPHandler := wishlisthandler.NewWishlistHandler(wishlistSvc)

	reviewRepository := reviewrepo.NewReviewRepository(pg)
	reviewSvc := reviewservice.NewReviewService(
		reviewRepository,
		catalogrepo.NewReviewProductReader(pg),
		orderrepo.NewReviewPurchaseReader(pg),
	)
	reviewHTTPHandler := reviewhandler.NewReviewHandler(reviewSvc)

	if err := authService.EnsureAdmin(ctx, cfg.Admin.Email, cfg.Admin.Password, cfg.Admin.Name); err != nil {
		log.Fatal().Err(err).Msg("admin bootstrap failed")
	}

	if !cfg.IsLocal() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	if err := trustedProxies.Install(router); err != nil {
		log.Fatal().Err(err).Msg("trusted proxy setup failed")
	}
	router.Use(middleware.RequestID())
	router.Use(middleware.RequestLogger(log))
	router.Use(middleware.CORS(cfg.CORS.AllowedOrigins))

	router.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "service": "sneakvault-backend"})
	})

	v1 := router.Group("/api/v1")
	v1.GET(
		"/health",
		middleware.RateLimit(rdb, "health", 120, time.Minute),
		healthHandler(pg, rdb, objectStore),
	)

	memberhandler.RegisterRoutes(v1, authHandler, addressHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)
	cataloghandler.RegisterRoutes(v1, catalogHTTPHandler, rdb)
	cataloghandler.RegisterAdminRoutes(v1, adminCatalogHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)
	orderhandler.RegisterRoutes(v1, orderHTTPHandler, shippingHTTPHandler, returnHTTPHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)
	paymenthandler.RegisterRoutes(v1, paymentHTTPHandler, rdb)
	wishlisthandler.RegisterRoutes(v1, wishlistHTTPHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)
	notificationhandler.RegisterRoutes(v1, notificationHTTPHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)
	reviewhandler.RegisterRoutes(v1, reviewHTTPHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)
	couponhandler.RegisterAdminRoutes(v1, couponHTTPHandler, rdb, cfg.JWT.Secret, rdb, tokenVersions)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	server := &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info().Str("addr", server.Addr).Msg("sneakvault backend listening")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}

func runProcessingRefundReconciliation(ctx context.Context, returns *orderservice.ReturnService, log zerolog.Logger) {
	reconcile := func() {
		runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		if err := returns.ReconcileProcessingRefunds(runCtx); err != nil {
			log.Error().Err(err).Msg("processing refund reconciliation failed")
		}
	}

	reconcile()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reconcile()
		}
	}
}

func runPendingPaymentReconciliation(ctx context.Context, payments *paymentservice.PaymentService, log zerolog.Logger) {
	reconcile := func() {
		runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		if err := payments.ReconcilePendingOrders(runCtx); err != nil {
			log.Error().Err(err).Msg("pending payment reconciliation failed")
		}
	}

	reconcile()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reconcile()
		}
	}
}

// healthHandler godoc
// @Summary Dependency health check
// @Tags system
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 503 {object} map[string]interface{}
// @Router /health [get]
func healthHandler(pg *postgres.Store, rdb *redis.Client, store minioplatform.ObjectStorage) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		checks := gin.H{
			"postgres": "ok",
			"redis":    "ok",
			"silo":     "ok",
		}
		healthy := true

		if err := pg.HealthCheck(ctx); err != nil {
			checks["postgres"] = "error"
			healthy = false
		}
		if err := rdb.HealthCheck(ctx); err != nil {
			checks["redis"] = "error"
			healthy = false
		}
		if err := store.HealthCheck(ctx); err != nil {
			checks["silo"] = "error"
			healthy = false
		}

		payload := gin.H{
			"status":  "ok",
			"version": "0.23.0-phase23",
			"checks":  checks,
		}
		if !healthy {
			payload["status"] = "degraded"
			c.JSON(http.StatusServiceUnavailable, response.Body{Success: false, Data: payload})
			return
		}
		response.OK(c, payload)
	}
}
