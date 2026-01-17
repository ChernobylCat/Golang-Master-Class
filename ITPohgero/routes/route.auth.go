package routes

import (
	"fira.itohgero.com/app/auth/controller"
	"fira.itohgero.com/middleware"
	"github.com/gin-gonic/gin"
)

var GROUP = "auth"
var REGISTER = "register"
var LOGIN = "login"
var PROFILE = "profile"

func EndpointForAuth(r *gin.Engine) {
	without := r.Group(GROUP)
	{
		without.POST(REGISTER, controller.RegisterHandler)
		without.POST(LOGIN, controller.LoginHandler)
	}
	with := r.Group(GROUP).
		Use(middleware.VerifyTokenMiddleware())
	{
		with.POST(PROFILE, controller.ProfileHandler)
	}
}
