package main

import (
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/di"
	"github.com/gin-gonic/gin"
)

func main() {
	container := di.NewContainer()

	r := gin.Default()

	r.POST("/register", container.UserHandler.Create)

	r.POST("/login", container.UserHandler.Login)

	r.GET("/users", container.UserHandler.FindAll)

	r.GET("/users/:id", container.UserHandler.FindByID)

	r.PUT("/users/:id", container.UserHandler.Update)

	r.DELETE("/users/:id", container.UserHandler.Delete)

	r.Run(":8080")
}
