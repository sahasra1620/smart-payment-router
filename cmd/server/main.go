package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/SPR/smart-payment-router/internal/config"
	_ "github.com/SPR/smart-payment-router/docs" // swagger docs
	"github.com/SPR/smart-payment-router/internal/gateway"
	"github.com/SPR/smart-payment-router/internal/handlers"
	"github.com/SPR/smart-payment-router/internal/middleware"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/services"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// @title           Smart Payment Router API
// @version         1.0
// @description     Intelligent payment gateway routing service. Routes payment requests to the optimal gateway based on configurable business rules.
// @termsOfService  http://swagger.io/terms/

// @contact.name   SPR Support
// @contact.email  support@spr.dev

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @schemes http https
func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("failed to load config: " + err.Error() + "\n")
		os.Exit(1)
	}

	utils.InitLogger(cfg.App.Env)
	defer utils.Sync()

	utils.Log.Info("starting smart-payment-router",
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	// ── Infrastructure ────────────────────────────────────────────────────────
	db, err := config.NewDatabase(&cfg.Database)
	if err != nil {
		utils.Log.Fatal("failed to connect to database", zap.Error(err))
	}
	utils.Log.Info("database connected")

	redisClient, err := config.NewRedisClient(&cfg.Redis)
	if err != nil {
		utils.Log.Fatal("failed to connect to redis", zap.Error(err))
	}
	utils.Log.Info("redis connected")

	// ── Repositories ──────────────────────────────────────────────────────────
	merchantRepo := repositories.NewMerchantRepository(db)
	gatewayRepo := repositories.NewGatewayRepository(db)
	historyRepo := repositories.NewRoutingHistoryRepository(db)

	// ── Services ──────────────────────────────────────────────────────────────
	healthService := services.NewGatewayHealthService(gatewayRepo, redisClient, cfg.Routing.CacheTTLSeconds)

	engine := router.BuildEngine(
		merchantRepo,
		gatewayRepo,
		float64(cfg.Routing.LatencyThresholdMS),
	)

	simulator := gateway.NewSimulator(gateway.DefaultConfigs())

	routingService := services.NewRoutingService(engine, simulator, historyRepo, gatewayRepo, healthService)

	// ── Handlers ──────────────────────────────────────────────────────────────
	routingHandler := handlers.NewRoutingHandler(routingService, historyRepo)
	gatewayHandler := handlers.NewGatewayHandler(healthService, gatewayRepo)
	merchantHandler := handlers.NewMerchantHandler(merchantRepo)

	// ── HTTP server ───────────────────────────────────────────────────────────
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestLogger())

	// System
	r.GET("/health", handlers.HealthCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Routing
		v1.POST("/route", routingHandler.RoutePayment)
		v1.GET("/route/:id", routingHandler.GetRouteByID)
		v1.GET("/history", routingHandler.GetHistory)

		// Gateways
		v1.GET("/gateways", gatewayHandler.ListGateways)
		v1.GET("/gateways/health", gatewayHandler.GetGatewayHealth)
		v1.PATCH("/gateways/:id/status", gatewayHandler.UpdateGatewayStatus)

		// Merchants
		v1.PATCH("/merchant/:id", merchantHandler.UpdateMerchant)
	}

	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		utils.Log.Info("server listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Log.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.Log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		utils.Log.Fatal("forced shutdown", zap.Error(err))
	}
	utils.Log.Info("server stopped")
}
