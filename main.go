package main

import (
	"automation-project/handlers"
	"automation-project/middlewares"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Automation Running")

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
