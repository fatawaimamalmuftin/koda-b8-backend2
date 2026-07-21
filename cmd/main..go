package main

import (
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/di"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	container := di.NewContainer()

	r := gin.Default()

	r.POST("/register", middleware.Auth(), container.UserHandler.Create)

	r.POST("/login", middleware.Auth(), container.UserHandler.Login)

	r.GET("/users", middleware.Auth(), container.UserHandler.FindAll)

	r.GET("/users/:id", middleware.Auth(), container.UserHandler.FindByID)

	r.PUT("/users/:id", middleware.Auth(), container.UserHandler.Update)

	r.DELETE("/users/:id", middleware.Auth(), container.UserHandler.Delete)

	r.Run(":8080")
}
