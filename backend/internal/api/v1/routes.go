package v1

import (
	"backend/internal/handlers"

	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, h *handlers.CalculationHandler) {
	apiV1 := e.Group("/api/v1")

	g := apiV1.Group("/calculations")
	{
		g.GET("", h.Get)
		g.POST("", h.Post)
		g.PATCH("/:id", h.Patch)
		g.DELETE("/:id", h.Delete)
		g.GET("/:id", h.GetByID)
	}
}
