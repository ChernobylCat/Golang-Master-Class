package controller

import (
	"fira.itohgero.com/app/auth/request"
	"fira.itohgero.com/app/auth/services"
	"fira.itohgero.com/handlers/json"
	"fira.itohgero.com/handlers/validation"
	"fira.itohgero.com/usecase"
	"github.com/gin-gonic/gin"
)

func RegisterHandler(c *gin.Context) {
	var req request.RegisterRequest
	err := c.ShouldBindJSON(&req)
	if validation.Error(c, err) {
		return
	}

	token, err, duplicate := services.CreateNewUser(c, req)
	if err != nil {
		json.ResponseTokenAuth(c, false, "error", token)
		return
	}

	if duplicate == "duplicate" {
		json.ResponseTokenAuth(c, false, "You is member, duplicate data in database (phone or email is recorded)", "")
		return
	}
	json.ResponseTokenAuth(c, true, "success", token)
}

func LoginHandler(c *gin.Context) {
	var req request.LoginRequest
	err := c.ShouldBindJSON(&req)
	if validation.Error(c, err) {
		return
	}

	token, err, status := services.Authenticated(c, req)
	if err != nil {
		json.ResponseTokenAuth(c, false, status, token)
		return
	}

	json.ResponseTokenAuth(c, true, "success", token)
}

func ProfileHandler(c *gin.Context) {
	resp, _ := usecase.IsLogin(c)
	json.Success(c, resp)
}
