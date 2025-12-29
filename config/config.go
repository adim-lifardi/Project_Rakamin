package config

import (
	"os"
)

type Config struct {
	Port      string
	DBUser    string
	DBPass    string
	DBHost    string
	DBName    string
	JWTSecret string
	UploadDir string
}

func Load() *Config {
	return &Config{
		Port:      getenv("PORT", "8080"),
		DBUser:    getenv("DB_USER", "root"),
		DBPass:    getenv("DB_PASS", ""),
		DBHost:    getenv("DB_HOST", "127.0.0.1:3306"),
		DBName:    getenv("DB_NAME", "rakamin"),
		JWTSecret: getenv("JWT_SECRET", "supersecret"),
		UploadDir: getenv("UPLOAD_DIR", "uploads"),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
