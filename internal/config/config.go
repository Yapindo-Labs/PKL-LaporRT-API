package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort            string
	DBPath             string
	JWTSecret          string
	CORSAllowedOrigins []string
}

func Load() *Config {
	_ = godotenv.Load()

	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		port = "8080"
	}

	dbPath := strings.TrimSpace(os.Getenv("DB_PATH"))
	if dbPath == "" {
		dbPath = "./lapor_rt.db"
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET wajib diisi di environment (.env)")
	}

	originsRaw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if originsRaw == "" {
		originsRaw = "http://localhost:3000"
	}

	var origins []string
	for _, origin := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &Config{
		AppPort:            port,
		DBPath:             dbPath,
		JWTSecret:          jwtSecret,
		CORSAllowedOrigins: origins,
	}
}
