package middleware

import (
	"fira.itohgero.com/constant"
	"fira.itohgero.com/handlers/json"
	"fira.itohgero.com/usecase"
	"github.com/gin-gonic/gin"
	"net/http"
)

func IsAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth, _ := usecase.IsLogin(c)
		if auth.Role != "admin" {
			json.NotVerify(c, constant.RoleIsWrong)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}
