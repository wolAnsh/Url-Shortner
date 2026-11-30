package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/wolAnsh/Url-Shortner/utils"
)

type Env struct {
	MongoURL   string
	DbName     string
	Collection string
	Port       string
}

func ReturnEnv() Env {
	if err := godotenv.Load(); err != nil {
		log.Println("Notice: No .env file loaded, reading configuration from environment")
	}

	return Env{
		MongoURL:   utils.GetEnv("MONGO_URL", "mongodb://localhost:27017"),
		DbName:     utils.GetEnv("DB_NAME", "url_shortener_db"),
		Collection: utils.GetEnv("COLLECTION_NAME", "urls"),
		Port:       utils.GetEnv("PORT", "8080"),
	}
}
