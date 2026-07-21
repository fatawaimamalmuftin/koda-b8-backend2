package middleware

import (
	"net/http"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/lib"
	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := ctx.GetHeader("Authorization")
		if token != "hallo" {
			ctx.JSON(http.StatusUnauthorized, lib.Response{
				Succsess: false,
				Massage:  "Unauthorization",
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
