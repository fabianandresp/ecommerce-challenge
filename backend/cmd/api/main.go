package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecommerce-challenge/internal/health"
	"ecommerce-challenge/internal/importer/productcsv"
	"ecommerce-challenge/internal/order"
	"ecommerce-challenge/internal/payment"
	"ecommerce-challenge/internal/product"
	"ecommerce-challenge/internal/router"
	"ecommerce-challenge/internal/shared/config"
	"ecommerce-challenge/internal/shared/database"
	"ecommerce-challenge/internal/shared/logger"
)

func main() {
	cfg := config.Load()
	appLogger := logger.New(cfg.Environment)

	slog.SetDefault(appLogger)

	db, err := database.Connect(cfg)
	if err != nil {
		appLogger.Error(
			"database connection failed",
			"error",
			err,
		)
		os.Exit(1)
	}

	sqlDB, err := db.DB()
	if err != nil {
		appLogger.Error(
			"failed to get database instance",
			"error",
			err,
		)
		os.Exit(1)
	}

	defer func() {
		if err := sqlDB.Close(); err != nil {
			appLogger.Error(
				"failed to close database connection",
				"error",
				err,
			)
		}
	}()

	if err := database.Migrate(db); err != nil {
		appLogger.Error(
			"database migration failed",
			"error",
			err,
		)
		os.Exit(1)
	}

	productRepository := product.NewRepository(db)
	productService := product.NewService(productRepository)
	productHandler := product.NewHandler(productService)

	productCSVImporter := productcsv.NewImporter(productService)
	productCSVHandler := productcsv.NewHandler(productCSVImporter)

	paymentService := payment.NewService()

	orderRepository := order.NewRepository(db)
	orderService := order.NewService(
		orderRepository,
		productRepository,
		paymentService,
	)
	orderHandler := order.NewHandler(orderService)

	healthHandler := health.NewHandler(
		cfg.AppName,
		cfg.AppVersion,
		cfg.Environment,
	)

	httpRouter := router.New(
		cfg.AllowedOrigin,
		healthHandler,
		productHandler,
		productCSVHandler,
		orderHandler,
	)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpRouter,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		appLogger.Info(
			"server started",
			"service",
			cfg.AppName,
			"version",
			cfg.AppVersion,
			"environment",
			cfg.Environment,
			"address",
			server.Addr,
		)

		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignal := make(
		chan os.Signal,
		1,
	)

	signal.Notify(
		shutdownSignal,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	select {
	case receivedSignal := <-shutdownSignal:
		appLogger.Info(
			"shutdown signal received",
			"signal",
			receivedSignal.String(),
		)

	case serverErr := <-serverErrors:
		if !errors.Is(serverErr, http.ErrServerClosed) {
			appLogger.Error(
				"server stopped unexpectedly",
				"error",
				serverErr,
			)
			os.Exit(1)
		}
	}

	shutdownContext, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownContext); err != nil {
		appLogger.Error(
			"graceful shutdown failed",
			"error",
			err,
		)
		os.Exit(1)
	}

	appLogger.Info("server stopped")
}
