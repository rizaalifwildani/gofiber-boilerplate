package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rizaalifwildani/gofiber-boilerplate/configs"
	"github.com/rizaalifwildani/gofiber-boilerplate/configs/databases"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	_ "github.com/rizaalifwildani/gofiber-boilerplate/documentation/collections/swagger"
	"github.com/rizaalifwildani/gofiber-boilerplate/infrastructure/middleware"
	"github.com/rizaalifwildani/gofiber-boilerplate/router"
	"github.com/rizaalifwildani/gofiber-boilerplate/usecases"
	"github.com/rizaalifwildani/gofiber-boilerplate/utils"
)

// @title ZE Partner SVC API
// @version 1.0
// @description This service provides partner management features.
// @license.name MIT
// @license.url http://opensource.org/licenses/MIT

// @host localhost:8101
// @BasePath /ze-partner-svc

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-Api-Key
func main() {
	// === Initialize ENV === //
	if err := godotenv.Load(); err != nil {
		panic(fmt.Errorf("failed to load .env file: %v", err))
	}

	// === Initialize Config === //
	app := configs.NewApp()
	configs.NewSwagger(app)
	postgres := databases.NewPostgres()
	repo := configs.NewRepositories(postgres)

	// === Initialize Middleware === //
	app.Use(middleware.CorsMiddleware())
	app.Use(middleware.RequestLogMiddleware())

	// === Initialize Usecase === //
	healthCheckUsecase := usecases.NewHealthCheckUsecase(
		postgres,
	)
	partnerUsecase := usecases.NewPartnerUsecase(
		postgres,
		repo.IPartnerRepository,
		repo.ICredentialRepository,
	)

	// === Initialize Router === //
	http := app.Group(os.Getenv(constants.ENV_APP_BASE_PATH))
	router.NewHealthCheckRouter(http, healthCheckUsecase)
	router.NewPartnerRouter(http, partnerUsecase)

	// === Initialize Memory === //
	// appMemLimit := os.Getenv(constants.ENV_APP_MEM_LIMIT)
	// debug.SetMemoryLimit(appConfig.MemoryLimit * 1024 * 1024)

	logger := utils.Logger()
	appPort, err := strconv.Atoi(os.Getenv(constants.ENV_APP_PORT))
	if err != nil {
		panic(fmt.Errorf("invalid ENV_APP_PORT data type"))
	}

	// Start server in a goroutine
	go func() {
		if err := app.Listen(fmt.Sprintf(":%d", appPort)); err != nil {
			logger.Error(fmt.Sprintf("failed to start server: %v", err))
			os.Exit(1) // Exit immediately if server fails to start
		}

	}()

	// Channel to listen for interrupt or terminate signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Block until a signal is received
	<-quit
	signal.Stop(quit) // Stop catching signals
	logger.Info("shutting down server")

	// Create a context with a timeout to allow ongoing requests to finish
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Attempt to gracefully shut down the server
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("server forced to shutdown: %v", err)
	}

	// Close database connection before exiting
	if postgres != nil {
		connection, err := postgres.DB.DB()
		if err == nil {
			connection.Close()
			log.Println("database connection closed")
		} else {
			log.Printf("failed to close database: %v", err)
		}
	}

	log.Printf("server exiting\n")
}
