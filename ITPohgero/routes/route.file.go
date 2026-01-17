package routes

import (
	"fira.itohgero.com/app/files/controller"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"net/http"
)

func EndpointForFile(r *gin.Engine) {
	without := r.Group("file").Use(gzip.Gzip(gzip.DefaultCompression))
	{
		without.StaticFS("", http.Dir("./storage"))
		without.POST("upload", controller.UploadFileHandler)
	}
}
