package main

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/marcelobritu/go-api-hexagonal/internal/adapter/config"
	"github.com/marcelobritu/go-api-hexagonal/internal/adapter/handler/http"
	"github.com/marcelobritu/go-api-hexagonal/internal/adapter/logger"
	"github.com/rs/zerolog/log"
)

func main() {
	logger.SetupLogger()

	config, err := config.New()
	if err != nil {
		log.Error().
			Err(err).
			Msg("Error loading environment variables")
		os.Exit(1)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			log.Error().
				Err(err).
				Int("status", code).
				Str("method", c.Method()).
				Str("path", c.Path()).
				Msg("Request error")
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(http.ZerologMiddleware())
	app.Use(recover.New())
	app.Use(cors.New())

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	listenAddr := fmt.Sprintf("%s:%s", config.HTTP.URL, config.HTTP.Port)
	if err := app.Listen(listenAddr); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
