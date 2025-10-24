package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/sub_api/api/handlers"
	"github.com/sub_api/api/routes"
	"github.com/sub_api/internal/config"
	"github.com/sub_api/internal/database/postgres"
	"github.com/sub_api/internal/repository"
	"github.com/sub_api/internal/service"
)

type App struct {
	Cfg      *config.Config
	FiberApp *fiber.App
	Storage  *pgx.Conn
	Service  service.SubscriptionService
}

func InitNewApp(ctx context.Context, cfg *config.Config) *App {

	// подключаемся к DB
	conn, err := postgres.NewPostgresDB(ctx, cfg.Postgres)
	if err != nil {
		slog.Error("Failed to connect postgres DB", "error", err)
		os.Exit(1)
	}
	slog.Info("Successfully connected to postgres DB")

	// запускаем миграции
	err = postgres.RunMigrations(&cfg.Postgres)
	if err != nil {
		slog.Error("Failed run migrations",
			"error", err)
		os.Exit(1)
	}
	slog.Info("Successfully ran migrations")

	// создание репозитория
	subRepo := repository.NewPostgresRepository(conn)

	// создание сервиса
	subService := service.NewSubscriptionService(subRepo)

	// создание приложения fiber
	app := fiber.New(fiber.Config{
		Prefork: false,
	})

	// подключение хэндлеров
	subHanlder := handlers.NewSubscriptionHandler(subService)

	// подключение роутов
	routes.InitRoutesForSubscriptions(app, subHanlder)
	routes.InitRouteForSwagger(app)

	return &App{
		Cfg:      cfg,
		FiberApp: app,
		Storage:  conn,
		Service:  subService,
	}
}

func (a *App) Start(ctx context.Context) {
	slog.Info("App started", "port", a.Cfg.ServerPort)

	go func() {
		err := a.FiberApp.Listen(fmt.Sprintf(":%s", a.Cfg.ServerPort))
		if err != nil {
			slog.Error("Failed to start app",
				"error", err)
			os.Exit(1)
		}
	}()
}

func (a *App) Stop(ctx context.Context) error {
	slog.Info("[!] Shutting down...")

	var stopErr = errors.New("")

	// закрываем соединение БД
	if err := postgres.ClosePostgresDB(ctx, a.Storage); err != nil {
		errors.Join(stopErr, err)
	}

	// закрываем соединение с сервером
	if err := a.FiberApp.ShutdownWithContext(ctx); err != nil {
		errors.Join(stopErr, err)
	}

	if stopErr.Error() != "" {
		return stopErr
	}
	return nil
}
