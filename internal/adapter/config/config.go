package config

import (
	"gohex101/internal/core/util"
	"os"
	"time"

	"github.com/joho/godotenv"
)

const (
	SessionKey       = "session"
	TicketKey        = "ticket"
	DefaultRootAdmin = "6132706368"
	SessionTimeOut   = 24 * time.Hour
)

type (
	Container struct {
		App    *App
		Server *Server
		Redis  *Redis
		DB     *DB
		HTTP   *HTTP
	}

	// App contains all the environment variables for the application
	App struct {
		Name string
		Env  string
	}

	// Server contains all the environment variables for the server
	Server struct {
		KeyCache    string
		Key         string
		Env         string
		RootAdminId string
	}

	// Redis contains all the environment variables for the cache service
	Redis struct {
		Host     string
		Port     string
		Password string
		DB       int
	}

	// Database contains all the environment variables for the database
	DB struct {
		URL    string
		DBName string
	}

	// HTTP contains all the environment variables for the http server
	HTTP struct {
		Env            string
		URL            string
		Port           string
		AllowedOrigins string
		Prefix         string
	}
)

func New() (*Container, error) {
	if util.GetEnv("APP_ENV", "development") != "production" {
		if _, err := os.Stat(".env"); err == nil {
			err := godotenv.Load()
			if err != nil {
				return nil, err
			}
		}
	}

	app := &App{
		Name: util.GetEnv("APP_NAME", ""),
		Env:  util.GetEnv("APP_ENV", ""),
	}

	server := &Server{
		KeyCache:    "server_key",
		Key:         util.GetEnv("SERVER_KEY", "AIzaSyCsvQ62z2GFWU9Uvk78ttKCJGDY"),
		Env:         util.GetEnv("SERVER_ENV", ""),
		RootAdminId: util.GetEnv("ROOT_ADMIN_ID", DefaultRootAdmin),
	}

	redis := &Redis{
		Host:     util.GetEnv("REDIS_HOST", "127.0.0.1"),
		Port:     util.GetEnv("REDIS_PORT", "6379"),
		Password: util.GetEnv("REDIS_PASSWORD", ""),
		DB:       util.AtoI(util.GetEnv("REDIS_DB", "0"), 0),
	}

	db := &DB{
		URL:    util.GetEnv("DB_URL", ""),
		DBName: util.GetEnv("DB_NAME", ""),
	}

	http := &HTTP{
		Env:            util.GetEnv("APP_ENV", ""),
		URL:            util.GetEnv("HTTP_URL", ""),
		Port:           util.GetEnv("HTTP_PORT", ""),
		AllowedOrigins: util.GetEnv("HTTP_ALLOWED_ORIGINS", ""),
		Prefix:         util.GetEnv("HTTP_PREFIX", ""),
	}
	return &Container{
		App:    app,
		Server: server,
		Redis:  redis,
		DB:     db,
		HTTP:   http,
	}, nil
}
