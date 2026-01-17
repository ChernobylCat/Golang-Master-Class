package main

import (
	"fira.itohgero.com/config"
	"fira.itohgero.com/config/env"
	"fira.itohgero.com/database"
	"fira.itohgero.com/logs"
	"fira.itohgero.com/routes"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/mvrilo/go-redoc"
	documentation "github.com/mvrilo/go-redoc/gin"
	"time"
)

func NoCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate, value")
		c.Header("Expires", "Thu, 01 Jan 1970 00:00:00 GMT")
		c.Header("Pragma", "no-cache")
		c.Next()
	}
}

func main() {
	log := logs.InitLog()
	log.Info("Starting application...")

	env.LoadENV(config.ENV)
	fmt.Print("Run in :" + config.ENV)

	//if config.MODE == "production" {
	//	gin.SetMode(gin.ReleaseMode)
	//}

	r := gin.Default()

	/* handle cors */
	r.Use(NoCache())
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowHeaders:     []string{"Authorization", "Origin", "Content-Length", "Content-Type"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	config.FileMaxUpload(r)

	doc := redoc.Redoc{
		Title:       "ItPohgero Service Documentation",
		Description: "Public Api from ItPohgero",
		SpecFile:    "./docs/openapi.yaml",
		SpecPath:    "/docs/openapi.yaml",
		DocsPath:    "/",
	}
	r.Use(documentation.New(doc))
	database.Connect()
	routes.RouteMain(r)
}
