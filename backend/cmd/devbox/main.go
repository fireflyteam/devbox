package main

import (
	"fmt"
	"log"

	"devbox/backend/internal/api"
	"devbox/backend/internal/config"
	"devbox/backend/internal/db"
	"devbox/backend/internal/storage"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	storageSvc, err := storage.NewService(cfg)
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.PATCH},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	server := api.NewServer(cfg, database, storageSvc)
	server.RegisterRoutes(e)

	addr := fmt.Sprintf(":%s", cfg.APIPort)
	log.Printf("[devbox] server starting on %s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
