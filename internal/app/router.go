package app

import (
	"kakapo/internal/setup"

	"github.com/labstack/echo/v5"
)

func registerRouter(e *echo.Echo) {
	setup.RegisterRouter(e)
}
