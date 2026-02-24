package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	DockerHost    string
	CaddyAdminURL string
	Environment   string
}

func Load() *Config {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "change-me-in-production-use-long-random-string"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://commandplane:commandplane@localhost:5432/commandplane?sslmode=disable"
	}

	dockerHost := os.Getenv("DOCKER_HOST")
	if dockerHost == "" {
		dockerHost = "unix:///var/run/docker.sock"
	}

	caddyAdmin := os.Getenv("CADDY_ADMIN_URL")
	if caddyAdmin == "" {
		caddyAdmin = "http://localhost:2019"
	}

	return &Config{
		Port:          port,
		DatabaseURL:   dbURL,
		JWTSecret:     jwtSecret,
		DockerHost:    dockerHost,
		CaddyAdminURL: caddyAdmin,
		Environment:   os.Getenv("APP_ENV"),
	}
}

func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		log.Printf("Invalid value for %s: %s, using default %d", key, val, defaultVal)
		return defaultVal
	}
	return n
}
