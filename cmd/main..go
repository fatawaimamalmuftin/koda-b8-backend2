package main

import (
	"net/http"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/di"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	container := di.NewContainer()

	r := gin.Default()

	r.Static("/uploads", "./uploads")

	r.Use(func(ctx *gin.Context) {
		ctx.Header("Access-Control-Allow-Origin", "http://localhost:5173")
		ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")

		if ctx.Request.Method == "OPTIONS" {
			ctx.AbortWithStatus(http.StatusOK)
			return
		}
		ctx.Next()
	})

	r.POST("/register", container.UserHandler.Create)

	r.POST("/login", container.UserHandler.Login)

	r.GET("/users", middleware.Auth(), container.UserHandler.FindAll)

	r.GET("/users/:id", middleware.Auth(), container.UserHandler.FindByID)

	r.PUT("/users/:id", middleware.Auth(), container.UserHandler.Update)

	r.DELETE("/users/:id", middleware.Auth(), container.UserHandler.Delete)

	r.PATCH("/users/:id/profile", middleware.Auth(), container.UserHandler.UploadProfile)

	r.Run(":8080")
}
