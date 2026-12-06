package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yehezkiel1086/jobboard/backend/internal/config"
	deliveryhttp "github.com/yehezkiel1086/jobboard/backend/internal/delivery/http"
	"github.com/yehezkiel1086/jobboard/backend/internal/infrastructure"
	"github.com/yehezkiel1086/jobboard/backend/internal/repository/postgres"
	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

func main() {
	runMigrate := flag.Bool("migrate", false, "run database migrations on startup")
	migrationsDir := flag.String("migrations-dir", "./migrations", "path to SQL migrations directory")
	runConsumer := flag.Bool("consumer", false, "run RabbitMQ event logger consumer")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to postgres", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	if *runMigrate {
		if err := postgres.RunMigrations(cfg.DatabaseURL, *migrationsDir); err != nil {
			logger.Error("failed to run migrations", slog.Any("error", err))
			os.Exit(1)
		}
		logger.Info("database migrations applied")
	}

	userRepo := postgres.NewUserRepo(pool)
	jobRepo := postgres.NewJobRepo(pool)
	appRepo := postgres.NewApplicationRepo(pool)

	hasher := infrastructure.NewBcryptHasher()
	tokenSvc := infrastructure.NewJWTService(cfg.JWTSecret, cfg.JWTTTL)

	storage, err := infrastructure.NewLocalFileStorage(cfg.UploadDir)
	if err != nil {
		logger.Error("failed to initialize file storage", slog.Any("error", err))
		os.Exit(1)
	}

	redisCache := infrastructure.NewRedisCache(cfg.RedisAddr, cfg.RedisPassword)
	defer func() {
		_ = redisCache.Close()
	}()
	eventPub := infrastructure.NewRabbitMQEventPublisher(cfg.RabbitMQURL, logger)
	defer eventPub.Close()

	if *runConsumer {
		go eventPub.StartConsumer(ctx)
	}

	seedUC := usecase.NewSeedUsecase(userRepo, hasher)
	if err := seedUC.SeedAdmin(ctx, cfg.AdminSeedEmail, cfg.AdminSeedPassword); err != nil {
		logger.Error("failed to seed admin user", slog.Any("error", err))
		os.Exit(1)
	}

	pgPinger := postgres.NewPinger(pool)
	redisPinger := infrastructure.NewRedisPinger(cfg.RedisAddr, cfg.RedisPassword)
	defer func() {
		_ = redisPinger.Close()
	}()
	rabbitPinger := infrastructure.NewRabbitMQPinger(cfg.RabbitMQURL)

	healthUC := usecase.NewHealthUsecase(pgPinger, redisPinger, rabbitPinger)
	healthHandler := deliveryhttp.NewHealthHandler(healthUC)

	authUC := usecase.NewAuthUsecase(userRepo, hasher, tokenSvc, cfg.JWTTTL)
	authHandler := deliveryhttp.NewAuthHandler(authUC)

	jobUC := usecase.NewJobUsecase(jobRepo, redisCache, logger)
	jobHandler := deliveryhttp.NewJobHandler(jobUC)

	appUC := usecase.NewApplicationUsecase(appRepo, jobRepo, storage, eventPub, cfg.MaxUploadMB, logger)
	appHandler := deliveryhttp.NewApplicationHandler(appUC)

	adminJobUC := usecase.NewAdminJobUsecase(jobRepo, redisCache, storage, eventPub, cfg.MaxUploadMB, logger)
	adminUserUC := usecase.NewAdminUserUsecase(userRepo, eventPub, logger)
	adminAppUC := usecase.NewAdminApplicationUsecase(appRepo, storage, eventPub, logger)
	adminHandler := deliveryhttp.NewAdminHandler(adminJobUC, adminUserUC, adminAppUC, tokenSvc)

	router := deliveryhttp.NewRouter(logger, tokenSvc, healthHandler, authHandler, jobHandler, appHandler, adminHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("starting HTTP server", slog.String("port", cfg.HTTPPort), slog.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
	}
}
