package main

import (
	"context"
	"fmt"
	"gohex101/internal/adapter/config"
	handler "gohex101/internal/adapter/handler"
	"gohex101/internal/adapter/logger"
	mongo "gohex101/internal/adapter/storage/mongo"
	mongoRepo "gohex101/internal/adapter/storage/mongo/repository"
	services "gohex101/internal/core/service"
	"gohex101/internal/core/util"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/alecthomas/kingpin/v2"
)

const (
	AppName = "Hexagonal"
	Version = "0.1.0"
)

var prod = util.GetEnv("APP_ENV", "development") == "prod"

func Init(c *config.Container) {
	// Log application configuration
	logger := logger.NewLogrusAdapter()
	logger.Info("Application Configuration")
	logger.Info(fmt.Sprintf("Server Key: %s", c.Server.Key))
	logger.Info(fmt.Sprintf("HTTP URL: %s", c.HTTP.URL))
	logger.Info(fmt.Sprintf("HTTP Port: %s", c.HTTP.Port))
	logger.Info(fmt.Sprintf("Database URI: %s", c.DB.URL))
	logger.Info(fmt.Sprintf("Database Name: %s", c.DB.DBName))
	ctx := context.Background()

	if c.Server.Key == "" {
		logger.Error("Server key is Required")
		os.Exit(1)

	}

	db, err := mongo.NewDatabase(ctx, c.DB)
	if err != nil {
		slog.Error("Error connecting to database", "error", err)
		os.Exit(1)
	}
	defer db.Close(ctx)
	slog.Info("Database migrated successfully")

	coffeeRepo := mongoRepo.NewMongoCoffeesRepository(db.Database.Collection("coffees"))
	coffeesService := services.NewCoffeesService(coffeeRepo)
	CoffeesHandler := handler.NewCoffeesHandler(coffeesService)
	router, err := handler.NewRouter(handler.RouterParam{
		Config:         c.HTTP,
		CoffeesHandler: *CoffeesHandler,
	})
	if err != nil {
		slog.Error("Error initializing router", "error", err)
		os.Exit(1)
	}

	// Start server
	listenAddr := fmt.Sprintf("%s:%s", c.HTTP.URL, c.HTTP.Port)
	slog.Info("Starting the HTTP server", "listen_address", listenAddr)
	if err := router.Start(listenAddr); err != nil {
		slog.Error("Error starting server", "error", err)
		os.Exit(1)
	}

}

func main() {

	config, err := config.New()
	if err != nil {

		slog.Error("Error loading environment variables", "error", err)
		os.Exit(1)
	}

	a := kingpin.New(filepath.Base(os.Args[0]), fmt.Sprintf("%s %s", AppName, Version))
	a.Version(Version)
	a.HelpFlag.Short('h')

	startCmd := a.Command("start", "Start the application server")

	switch kingpin.MustParse(a.Parse(os.Args[1:])) {
	case startCmd.FullCommand():
		slog.Info("===== Starting application at", time.Now().Format(time.ANSIC), "PRODUCTION:", strconv.FormatBool(prod), "=====")
		Init(config)
	}

}
