package setup

import "github.com/labstack/echo/v5"

func RegisterRouter(e *echo.Echo) {
	e.POST("/setup", SetupHandler)
}
