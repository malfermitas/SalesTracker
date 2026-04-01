package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	httphandler "salestracker/internal/delivery/http"
	"syscall"

	"salestracker/internal/config"
	"salestracker/internal/repository/postgres"
	"salestracker/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Postgres.ConnectionTimeout())
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("init postgres pool: %v", err)
	}
	defer pool.Close()

	itemRepository := postgres.NewItemRepository(pool)
	analyticsRepository := postgres.NewAnalyticsRepository(pool)

	itemService := service.NewItemService(itemRepository)
	analyticsService := service.NewAnalyticsService(analyticsRepository)
	exportService := service.NewExportService(itemRepository)

	router := httphandler.NewRouter(httphandler.Dependencies{
		DB:               pool,
		ItemService:      itemService,
		AnalyticsService: analyticsService,
		ExportService:    exportService,
	})

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout(),
		WriteTimeout:      cfg.HTTP.WriteTimeout(),
		IdleTimeout:       cfg.HTTP.IdleTimeout(),
	}

	go func() {
		log.Printf("salestracker listening on %s (%s)", cfg.HTTP.Addr, cfg.Env)
		if serveErr := server.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Fatalf("http server error: %v", serveErr)
		}
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignal

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout())
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
