package main

import (
	"context"
	"log"
	"time"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"github.com/wolAnsh/Url-Shortner/config"
	"github.com/wolAnsh/Url-Shortner/handler"
	"github.com/wolAnsh/Url-Shortner/internal/db"
	"github.com/wolAnsh/Url-Shortner/internal/repository"
	"github.com/wolAnsh/Url-Shortner/internal/service"
)

func main() {
	env := config.ReturnEnv()

	mongoDB := db.NewMongoDB()
	collection, err := mongoDB.Init(env.Collection)
	if err != nil {
		log.Fatalf("Failed to initialize MongoDB: %v", err)
	}
	defer func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoDB.Disconnect(disconnectCtx); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	urlRepository := repository.NewURLRepository(collection)
	urlService := service.NewURLService(urlRepository)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handler.NewHandler(urlService)

	// API routes
	v1 := e.Group("/api/v1")
	v1.GET("/health", h.HealthCheck)
	v1.POST("/short", h.ShortURL)
	v1.POST("/original", h.GetOriginalURL)

	// Redirection endpoint
	e.GET("/:redirect", h.Redirect)

	log.Printf("Starting URL Shortener server on :%s", env.Port)
	e.Logger.Fatal(e.Start(":" + env.Port))
}
