package main

import (
	"log"

	"meme-gen-be/config"
	"meme-gen-be/middleware"
	"meme-gen-be/routes"

	"github.com/gofiber/fiber/v2"
)

// @title           Meme Gen API
// @version         1.0
// @description     API for generating memes
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.example.com/support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:9000
// @BasePath  /api

// @schemes   http https
func main() {
	// Load configuration
	cfg := config.Load()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Meme Gen API",
	})

	// Setup middleware
	middleware.SetupMiddleware(app)

	// Setup routes
	routes.SetupRoutes(app)

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
