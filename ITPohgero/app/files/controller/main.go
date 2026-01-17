package controller

import (
	"fira.itohgero.com/app/files/request"
	"fira.itohgero.com/app/files/service"
	"fira.itohgero.com/config"
	"fira.itohgero.com/handlers/json"
	"fira.itohgero.com/handlers/validation"
	"fira.itohgero.com/usecase"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"path/filepath"
)

func UploadFileHandler(c *gin.Context) {
	var bindFile request.BindFile

	// Bind file
	err := c.ShouldBind(&bindFile)
	if validation.Error(c, err) {
		return
	}

	// Save uploaded file
	file := bindFile.File

	// Create new directory is nothing
	if _, err := os.Stat(config.FilePath + "/" + bindFile.Category); os.IsNotExist(err) {
		if err := os.MkdirAll(config.FilePath+"/"+bindFile.Category, 0755); err != nil {
			json.Error(c, err.Error())
			return
		}
	}

	filename := usecase.UuidGenerate() + filepath.Ext(file.Filename)
	dst := config.FilePath + "/" + bindFile.Category + "/" + filename
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.String(http.StatusBadRequest, fmt.Sprintf("upload file err: %s", err.Error()))
		return
	}
	err = service.SaveFile(bindFile.Title, dst, bindFile.Category)
	if err != nil {
		json.Error(c, err.Error())
		return
	}

	json.Success(c, gin.H{
		"filename":    filename,
		"destination": dst,
		"category":    bindFile.Category,
		"url":         os.Getenv("APP_URL") + "/file/" + bindFile.Category + "/" + filename,
	})
}
