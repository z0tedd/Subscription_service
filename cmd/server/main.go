package main

import (
	"context"
	"fmt"
	"log"
	"service/internal/application"
	"service/internal/config"
	"service/internal/infrastructure"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	cfg, err := config.NewWithViper()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.DB,
		cfg.Postgres.SSLMode,
	)
	log.Printf("dsn string: %s\n", dsn)

	db, err := infrastructure.NewDB(context.Background(), dsn, int32(cfg.Postgres.MaxOpenConns), cfg.Postgres.ConnMaxLifetime)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer db.Close()

	repo := infrastructure.NewRepository(db)
	srv := application.NewMyServer(repo)

	app := fiber.New()
	app.Use(cors.New())
	application.RegisterHandlers(app, srv)

	log.Printf("Server started at http://localhost:%s", cfg.Server.Port)

	if err := app.Listen(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
