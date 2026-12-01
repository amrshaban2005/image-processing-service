package main

import (
	"context"
	"errors"
	httpadapter "image-processing-service/internal/adapters/inbound/http"
	"image-processing-service/internal/adapters/inbound/worker"
	"image-processing-service/internal/adapters/outbound/memory"
	"image-processing-service/internal/adapters/outbound/postgres"
	"image-processing-service/internal/adapters/outbound/processor"
	"image-processing-service/internal/adapters/outbound/queue"
	"image-processing-service/internal/adapters/outbound/security"
	"image-processing-service/internal/adapters/outbound/storage"
	"image-processing-service/internal/application"
	"image-processing-service/internal/config"
	"image-processing-service/internal/dbmigrate"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// setup the logger
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// load config
	cfg := config.Load()

	if len(cfg.JWTSecret) < 32 {
		slog.Error("JWT_SECRET must contain at least 32 bytes")
		os.Exit(1)
	}

	// load db and migrations
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pgPool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		slog.Error("postgres pool", "error", err)
		os.Exit(1)
	}
	if err := pgPool.Ping(ctx); err != nil {
		pgPool.Close()
		slog.Error("postgres ping", "error", err)
		os.Exit(1)
	}

	if err := dbmigrate.Migrate(cfg.PostgresDSN); err != nil {
		pgPool.Close()
		slog.Error("postgres migrate", "error", err)
		os.Exit(1)
	}

	slog.Info("database connected")

	// Initialize outbound adapters
	userRepo := postgres.NewUserRepository(pgPool)
	imageRepo := postgres.NewImageRepository(pgPool)
	jobRepo := memory.NewJobRepository()

	passwordHasher := security.NewBcryptHasher()
	fileStorage := storage.NewLocalStorage(cfg.StoragePath)
	imageProcessor := processor.NewImageProcessor()
	jobQueue := queue.NewChannelQueue(100)

	tokenProvider := security.NewJWTProvider(
		cfg.JWTSecret,
		30*time.Minute,
	)

	// Initialize application service
	authService := application.NewAuthService(
		userRepo,
		passwordHasher,
		tokenProvider,
	)
	imageService := application.NewImageService(
		imageRepo,
		fileStorage,
		imageProcessor,
	)

	transformService := application.NewTransformService(
		imageRepo,
		jobRepo,
		fileStorage,
		imageProcessor,
		jobQueue,
	)

	// Initialize inbound adapter
	authHandler := httpadapter.NewAuthHandler(authService)
	imageHandler := httpadapter.NewImageHandler(imageService)
	transformHandler := httpadapter.NewTransformHandler(
		transformService,
	)

	workerPool := worker.NewWorkerPool(jobQueue.Jobs(), transformService, 3)
	workerPool.Start()

	// initialize the server
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc(
		"POST /api/v1/auth/register",
		authHandler.Register,
	)
	mux.HandleFunc(
		"POST /api/v1/auth/login",
		authHandler.Login,
	)
	requireAuth := httpadapter.RequireAuth(tokenProvider)

	mux.Handle(
		"POST /api/v1/images",
		requireAuth(http.HandlerFunc(imageHandler.Upload)),
	)

	mux.Handle(
		"GET /api/v1/images",
		requireAuth(http.HandlerFunc(imageHandler.List)),
	)

	mux.Handle(
		"GET /api/v1/images/{id}",
		requireAuth(http.HandlerFunc(imageHandler.Get)),
	)

	mux.Handle(
		"GET /api/v1/images/{id}/file",
		requireAuth(http.HandlerFunc(imageHandler.GetFile)),
	)

	mux.Handle(
		"POST /api/v1/images/{id}/transform",
		requireAuth(http.HandlerFunc(transformHandler.Submit)),
	)

	mux.Handle(
		"GET /api/v1/jobs/{id}",
		requireAuth(http.HandlerFunc(transformHandler.GetJob)),
	)

	mux.Handle(
		"GET /api/v1/images/{id}/download",
		requireAuth(http.HandlerFunc(imageHandler.Download)),
	)

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	errCh := make(chan error, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	go func() {
		slog.Info("HTTP server starting", "port", cfg.HTTPPort)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			errCh <- err

		}
	}()

	select {
	case sig := <-quit:
		slog.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		slog.Error("server error", "error", err)
	}

	// 1. Gracefully shut down HTTP server
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(), 15*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		_ = server.Close()
		os.Exit(1)
	}

	// 2. Close the job channel
	jobQueue.Close()

	// 3. Wait for workers to finish
	workersDone := make(chan struct{})

	go func() {
		workerPool.Wait()
		close(workersDone)
	}()

	// 4. Wait for completion or timeout
	select {
	case <-workersDone:
		slog.Info("all workers stopped")

	case <-time.After(15 * time.Second):
		slog.Error("worker shutdown timeout")
		os.Exit(1)
	}

	slog.Info("shutdown complete")
}
