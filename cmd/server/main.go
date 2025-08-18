package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/z0tedd/Subscription_service/internal/application"
	"github.com/z0tedd/Subscription_service/internal/config"
	"github.com/z0tedd/Subscription_service/internal/infrastructure"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiber_logger "github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg, err := config.NewWithViper()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}
	loggingLevel := slog.Level(0)
	err = loggingLevel.UnmarshalText([]byte(cfg.Server.LoggingLevel))
	if err != nil {
		loggingLevel = slog.LevelInfo
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: loggingLevel}))

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.DB,
		cfg.Postgres.SSLMode,
	)

	db, err := infrastructure.NewDB(context.Background(), dsn, cfg.Postgres.MaxOpenConns, cfg.Postgres.ConnMaxLifetime)
	if err != nil {
		logger.Error("db init: %v", slog.Any("error-msg", err.Error()))
		return
	}
	defer db.Close()

	repo := infrastructure.NewRepository(db, logger)
	srv := application.NewSubscriptionServer(repo, logger)

	app := fiber.New()
	app.Use(cors.New())
	app.Use(fiber_logger.New(fiber_logger.Config{
		Format: "[${ip}]:${port} ${status} - ${method} ${path}\n",
	}))
	application.RegisterHandlers(app, srv)

	logger.Info(fmt.Sprintf("Server started at http://localhost:%s", cfg.Server.Port))

	if err := app.Listen(":" + cfg.Server.Port); err != nil {
		logger.Error("server startup: %v", slog.Any("error-msg", err.Error()))
		return
	}
}
