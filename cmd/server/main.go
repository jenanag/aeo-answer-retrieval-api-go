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

	_ "aeo-answer-retrieval-api-go/docs"
	"aeo-answer-retrieval-api-go/internal/api"
	"aeo-answer-retrieval-api-go/internal/config"
	"aeo-answer-retrieval-api-go/internal/provider"
	"aeo-answer-retrieval-api-go/internal/service"
)

// @title AEO Answer Retrieval API
// @version 1.0
// @description Stateless internal microservice for retrieving a single AI answer-engine response to a given query, including any natively provided citations.
// @BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("configuration invalid", "error", err.Error())
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	validator, err := api.NewRequestValidator()
	if err != nil {
		logger.Error("validator initialization failed", "error", err.Error())
		os.Exit(1)
	}

	httpClient := &http.Client{}
	providerFactory := provider.NewFactory(httpClient)
	useCase := service.NewAnswerRetrievalService(providerFactory, cfg.ProviderCallTimeout)
	handler := api.NewHandler(useCase, validator, logger, cfg.MaxRequestBodyBytes, providerFactory != nil)
	router := api.NewRouter(handler, logger)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port, "app_env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", "error", err.Error())
		os.Exit(1)
	}
	logger.Info("server stopped")
}
