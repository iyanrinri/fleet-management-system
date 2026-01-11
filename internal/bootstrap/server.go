package bootstrap

import (
	"database/sql"
	"log"
	"time"

	"fleet-management-system/internal/config"
	http_delivery "fleet-management-system/internal/delivery/http"
	mqtt_delivery "fleet-management-system/internal/delivery/mqtt"
	"fleet-management-system/internal/delivery/rabbitmq"
	"fleet-management-system/internal/repository"
	"fleet-management-system/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	_ "github.com/lib/pq"
)

func Run() {
	cfg := config.Load()

	// Database Connection
	db := connectDB(cfg.DB)
	defer db.Close()

	// Migration Process
	vehicleRepo := repository.NewVehicleRepository(db)
	if err := vehicleRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to init vehicle schema: %v", err)
	}

	locationRepo := repository.NewLocationRepository(db)
	if err := locationRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to init location schema: %v", err)
	}

	// Setup-RabbitMQ
	rabbitPublisher := connectRabbitMQ(cfg.RabbitMQ.URL)
	defer rabbitPublisher.Close()

	startRabbitConsumer(cfg.RabbitMQ.URL)

	// set Usecase / bisnis logic & repo
	uc := usecase.NewLocationUsecase(locationRepo, vehicleRepo, rabbitPublisher)

	// MQTT Subscriber
	subscriber := mqtt_delivery.NewSubscriber(cfg.MQTT.Broker, uc)
	go subscriber.Subscribe()

	app := fiber.New()
	app.Use(cors.New())

	handler := http_delivery.NewLocationHandler(uc)
	http_delivery.RegisterRoutes(app, handler)

	// Start Server
	log.Println("Server running on port 8080")
	log.Fatal(app.Listen(":8080"))
}

func connectDB(cfg config.DBConfig) *sql.DB {
	var db *sql.DB
	var err error

	// retry 10x jia database belum ready
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", cfg.ConnectionString())
		if err == nil {
			if err = db.Ping(); err == nil {
				// Set Connection Pool settings
				db.SetMaxOpenConns(25)
				db.SetMaxIdleConns(25)
				db.SetConnMaxLifetime(5 * time.Minute)

				log.Println("Connected to Database")
				return db
			}
		}
		log.Printf("Failed to connect to DB: %v. Retrying in 2s...", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("Could not connect to database after retries: %v", err)
	return nil
}

func connectRabbitMQ(url string) *rabbitmq.Publisher {
	rabbitPublisher, err := rabbitmq.NewPublisher(url)
	if err != nil {
		log.Printf("Warning: Failed to connect to RabbitMQ: %v. Retrying...", err)
		time.Sleep(5 * time.Second)
		rabbitPublisher, err = rabbitmq.NewPublisher(url)
		if err != nil {
			log.Fatalf("RabbitMQ Connection Failed: %v", err)
		}
	}
	log.Println("Connected to RabbitMQ")
	return rabbitPublisher
}

func startRabbitConsumer(url string) {
	rabbitConsumer, err := rabbitmq.NewConsumer(url)
	if err == nil {
		rabbitConsumer.StartConsuming()
	} else {
		log.Printf("Failed to start RabbitMQ Consumer: %v", err)
	}
}
