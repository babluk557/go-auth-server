package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	MongoURI   string
	AuthDBName string
	AppDBName  string
	JWTSecret  string
}


var AppConfig Config

func LoadEnv() {

	err := godotenv.Load()

	if err != nil {
		log.Println(".env file not found")
	}

	AppConfig = Config{
		Port:       getEnv("PORT", "8080"),
		MongoURI:   getEnv("MONGO_URI", ""),
		AuthDBName: getEnv("AUTH_DB_NAME", "auth_db"),
		AppDBName:  getEnv("APP_DB_NAME", "app_db"),
		JWTSecret:  getEnv("JWT_SECRET", ""),
	}
	
}

func getEnv(key, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
