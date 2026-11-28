package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
)

func StartServer() {
	e := echo.New()

	registerRouter(e)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	server := echo.StartConfig{
		Address:         ":8000",
		GracefulTimeout: 5 * time.Second,
	}

	if err := server.Start(ctx, e); err != nil {
		e.Logger.Error("Failed to start kakapo", "error", err)
	}
}
