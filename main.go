package main

import (
	"automation-project/handlers"
	"automation-project/middlewares"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Automation Running")

	// load file .env
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	r := gin.Default()

	// public routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// protected routes
	api := r.Group("/api")
	api.Use(middlewares.AuthMiddleware())
	{
		// SMTP routes
	}

	r.Run(":8080")
}
