package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"internal-ltransfer/internal/config"
	"internal-ltransfer/internal/database"
	"internal-ltransfer/internal/handler"
	"internal-ltransfer/internal/logger"
	"internal-ltransfer/internal/middleware"
	"internal-ltransfer/internal/repository"
	"internal-ltransfer/internal/service"
	"internal-ltransfer/internal/telemetry"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Initialize structured logging
	logger.InitLogger()
	log := logger.GetLogger()

	log.Info().Msg("Starting internal transfers service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize telemetry
	_, err = telemetry.InitTelemetry()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize telemetry")
	}
	log.Info().Msg("Telemetry initialized")

	// Initialize database connection
	dbConfig := database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	}

	db, err := database.NewConnection(dbConfig)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Str("host", cfg.Database.Host).Int("port", cfg.Database.Port).Msg("Connected to database")

	// Configure connection pool
	db.SetMaxOpenConns(25)                 // Maximum open connections
	db.SetMaxIdleConns(5)                  // Maximum idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Maximum connection lifetime

	// Initialize database schema
	if err := database.InitSchema(db); err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database schema")
	}
	log.Info().Msg("Database schema initialized")

	// Initialize repositories
	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	// Initialize services
	accountService := service.NewAccountService(accountRepo)
	transactionService := service.NewTransactionService(db, accountRepo, transactionRepo)

	// Initialize handlers
	accountHandler := handler.NewAccountHandler(accountService)
	transactionHandler := handler.NewTransactionHandler(transactionService)
	healthHandler := handler.NewHealthHandler(db)

	// Setup router
	router := mux.NewRouter()

	// Apply middleware stack
	router.Use(middleware.RequestIDMiddleware)  // Add request ID first
	router.Use(middleware.LoggingMiddleware)     // Then logging
	router.Use(middleware.TelemetryMiddleware)   // Then telemetry

	// Account endpoints
	router.HandleFunc("/accounts", accountHandler.CreateAccount).Methods("POST")
	router.HandleFunc("/accounts/{account_id}", accountHandler.GetAccount).Methods("GET")

	// Transaction endpoints
	router.HandleFunc("/transactions", transactionHandler.CreateTransaction).Methods("POST")

	// Health check endpoints
	router.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET")
	router.HandleFunc("/ready", healthHandler.ReadinessCheck).Methods("GET")
	router.HandleFunc("/live", healthHandler.LivenessCheck).Methods("GET")

	// Metrics endpoint (Prometheus)
	router.Handle("/metrics", promhttp.Handler()).Methods("GET")

	// Start server with graceful shutdown
	addr := fmt.Sprintf(":%d", cfg.ServerPort)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// Channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		log.Info().Str("addr", addr).Msg("Starting server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	log.Info().Msg("Server is ready to accept requests")

	// Wait for interrupt signal
	<-quit
	log.Info().Msg("Shutdown signal received, shutting down gracefully...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server stopped gracefully")
}
