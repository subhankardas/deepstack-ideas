package server

import (
	"log"
	"log/slog"

	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/subhankardas/deepstack-ideas/foodflix/config"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/broker"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/event"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/handler"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/repository"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/service"
)

// New initializes and returns a new Fiber application.
func New() *fiber.App {
	// Create Fiber app
	app := fiber.New(fiber.Config{
		StrictRouting: false,
	})

	// Setup logger
	logger := config.NewLogger()
	slog.SetDefault(logger)

	// Setup Kafka producer
	kafkaBrokerURL := os.Getenv("KAFKA_BROKER_URL")
	if kafkaBrokerURL == "" {
		log.Fatal("KAFKA_BROKER_URL environment variable is not set.")
	}
	kafkaProducer := broker.NewKafkaProducer(kafkaBrokerURL)
	menuEventPublisher := event.NewMenuEventPublisher(kafkaProducer)

	// Setup layers
	db := config.NewBunDB()
	menuRepository := repository.NewMenuRepository(db)
	menuService := service.NewMenuService(menuRepository, menuEventPublisher)
	menuHandler := handler.NewMenuHandler(menuService, logger)

	// Setup routes
	handler.SetupRoutes(app, menuHandler)

	return app
}
