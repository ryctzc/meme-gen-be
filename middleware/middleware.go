package middleware

import (
	"meme-gen-be/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// SetupMiddleware configures application middleware
func SetupMiddleware(app *fiber.App) {
	cfg := config.Load()

	// CORS configuration - permissive for development and Swagger UI
	corsConfig := cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS,HEAD",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With,Access-Control-Allow-Origin",
		ExposeHeaders:    "Content-Length,Content-Type",
		AllowCredentials: false, // Set to false when using wildcard origin
		MaxAge:           86400, // 24 hours
	}

	// In production, restrict to specific origins
	if cfg.Env != "development" {
		corsConfig.AllowOrigins = "http://localhost:9000,http://127.0.0.1:9000"
		corsConfig.AllowCredentials = true
	}

	// CORS middleware - must be before other middleware
	app.Use(cors.New(corsConfig))

	// Recover from panics
	app.Use(recover.New())

	// Logger middleware
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
}
