package main

import (
	v1 "backend/internal/api/v1"
	calcServ "backend/internal/calculationService"
	"backend/internal/config"
	"backend/internal/db"
	"backend/internal/handlers"
	"backend/internal/pgk/logger"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// in functions - already handles errors with Fatal
	log := logger.Init()
	conf := config.Load()

	dsn := conf.DB.DSN()
	database := db.InitDB(dsn)

	repository := calcServ.NewCalculationRepository(database)

	service := calcServ.NewCalculationService(repository)
	handler := handlers.NewCalculationHandler(service)

	e := echo.New()

	e.Use(middleware.RequestLogger())

	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	v1.SetupRoutes(e, handler)

	log.Fatal(e.Start(":8080"))
}
