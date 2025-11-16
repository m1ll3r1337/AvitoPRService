package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m1ll3r1337/AvitoPRService/config"
	"github.com/m1ll3r1337/AvitoPRService/internal/http"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/handler"
	"github.com/m1ll3r1337/AvitoPRService/internal/logger"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/postgres"
	"github.com/m1ll3r1337/AvitoPRService/internal/service"
	"github.com/m1ll3r1337/AvitoPRService/internal/token"
)

func main() {
	cfg, err := config.Load(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	zapLog, err := logger.New(cfg.Environment, cfg.LogLevel)
	if err != nil {
		log.Fatal("cannot create zap logger:", err)
	}

	dbSource := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBSSLMode)

	dbpool, err := pgxpool.New(context.Background(), dbSource)
	if err != nil {
		zapLog.Fatal("Failed to connect to DB: " + err.Error())
	}
	store := postgres.NewSQLStore(dbpool)

	validate := validator.New()
	err = model.RegisterCustomValidators(validate)
	if err != nil {
		zapLog.Fatal("Failed to register custom validators: " + err.Error())
	}

	healthService := service.NewHealthService(store.DB)
	healthHandler := handler.NewHealthHandler(healthService)

	teamRepo := postgres.NewTeamRepository(store)
	teamService := service.NewTeamService(teamRepo, validate)
	teamHandler := handler.NewTeamHandler(teamService)

	userRepo := postgres.NewUserRepository(store)
	userService := service.NewUserService(userRepo, validate)
	userHandler := handler.NewUserHandler(userService)

	prRepo := postgres.NewPRRepository(store)
	prService := service.NewPullRequestsService(prRepo, validate)
	prHandler := handler.NewPRHandler(prService)

	maker, err := token.NewPasetoMaker(cfg.SymmetricKey)
	tokenService := service.NewTokenService(maker)
	tokenHandler := handler.NewTokenHandler(tokenService)

	server := http.NewServer(cfg, zapLog, maker, healthHandler, teamHandler, userHandler, prHandler, tokenHandler)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.Run(); err != nil {
			zapLog.Fatal("Server error " + err.Error())
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		zapLog.Fatal("Server shutdown" + err.Error())
	}

	zapLog.Info("Server shutdown complete")
}
