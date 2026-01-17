package env

import (
	"github.com/joho/godotenv"
	"log"
)

func LoadENV(ENVIRONMENT string) {
	var envFile string
	switch ENVIRONMENT {
	case "local":
		envFile = ".env.local"
	case "prod":
		envFile = ".env"
	default:
		log.Fatal("Unknown environment: ", ENVIRONMENT)
	}
	err := godotenv.Load(envFile)
	if err != nil {
		log.Fatalf("Error loading %s file: %s", envFile, err)
	}
}
