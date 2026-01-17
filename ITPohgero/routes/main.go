package routes

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"runtime"
)

func RouteMain(r *gin.Engine) {
	r.GET("/health", Health())
	EndpointForAuth(r)
	EndpointForFile(r)

	err := r.Run(":" + os.Getenv("PORT"))
	if err != nil {
		return
	}
}

func Health() func(c *gin.Context) {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"App":             "app.app_itpohgero.id",
			"OperatingSystem": runtime.GOOS,
		})
	}
}
