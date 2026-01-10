package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"go-boilerplate-monolith/internal/app"
	"go-boilerplate-monolith/internal/config"
	"go-boilerplate-monolith/internal/shared/db"
	"go-boilerplate-monolith/internal/shared/logger"
)

func main() {
	_ = godotenv.Load()
	if err := godotenv.Overload(); err != nil {
		log.Printf("env_load_warning: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	lg, err := logger.New(cfg.Env)
	if err != nil {
		panic(err)
	}

	v := validator.New()

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		lg.Fatal("db_connect_error", zap.Error(err))
	}

	f := app.New(cfg, lg)
	app.SetupRoutes(f, lg, database, v)

	go func() {
		if err := f.Listen(":" + cfg.Port); err != nil {
			lg.Fatal("fiber_listen_error", zap.Error(err))
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := f.Shutdown(); err != nil {
		lg.Error("fiber_shutdown_error", zap.Error(err))
	}

	app.Shutdown(shutCtx, lg, database)
}
