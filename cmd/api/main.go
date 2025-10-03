package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"ots74-api/internal/config"
	"ots74-api/internal/database"
	"ots74-api/pkg/utils"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	app := fiber.New(fiber.Config{
		AppName:       "OTS74 API v1.0.0",
		ServerHeader:  "Fiber",
		StrictRouting: false,
		CaseSensitive: false,
		ErrorHandler:  customErrorHandler,
	})

	setupMiddleware(app, cfg)

	setupRoutes(app)

	startServer(app, cfg.App.Port)
}

func setupMiddleware(app *fiber.App, cfg *config.Config) {
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${method} ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
		TimeZone:   "Local",
	}))

	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORS.AllowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
}

func setupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	/* 
	GET /api/v1/health
	*/
	api.Get("/health", healthCheckHandler)
}

func healthCheckHandler(c fiber.Ctx) error {
	dbStatus := "connected"
	if err := database.HealthCheck(); err != nil {
		dbStatus = "disconnected"
		log.Printf("Database health check failed: %v", err)
	}

	response := fiber.Map{
		"status":    "ok",
		"timestamp": time.Now().Format(time.RFC3339),
		"dbStatus":  dbStatus,
	}

	return utils.SendSuccess(c, fiber.StatusOK, response)
}

func customErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	log.Printf("Error: %v", err)

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error":   message,
	})
}

func startServer(app *fiber.App, port string) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", port)
		log.Printf("Server starting on http://localhost%s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	if err := app.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

