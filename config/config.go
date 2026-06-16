package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort string
	MongoURI   string
	MongoDB    string
	JWTSecret  string
	JWTExpiry  time.Duration
}

func Load() *Config {
	hours, err := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	if err != nil {
		hours = 24
	}
	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		MongoURI:   getEnv("MONGO_URI", "mongodb+srv://totototoland1101_db_user:TestPass123!@cluster0.ca7msvr.mongodb.net/?appName=Cluster0"),
		MongoDB:    getEnv("MONGO_DB", "user_management"),
		JWTSecret:  getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiry:  time.Duration(hours) * time.Hour,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
