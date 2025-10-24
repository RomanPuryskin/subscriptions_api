package main

// @title subscriptions API
// @version 1.0
import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/sub_api/docs"
	"github.com/sub_api/internal/app"
	"github.com/sub_api/internal/config"
	"github.com/sub_api/internal/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatalf("Failed to load config: %s", err)
	}

	logger.InitLogger(&cfg.Logger)

	app := app.InitNewApp(context.Background(), cfg)

	app.Start(context.Background())

	<-ctx.Done()
	err = app.Stop(context.Background())
	if err != nil {
		slog.Error("Failed shutdown", "error", err)
		os.Exit(1)
	}
	slog.Info("Gracefully stopped")
}
