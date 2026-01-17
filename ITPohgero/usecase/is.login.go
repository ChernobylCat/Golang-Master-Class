package usecase

import (
	"encoding/json"
	"fira.itohgero.com/database"
	"fira.itohgero.com/entities"
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"strings"
)

type IsLoginUser struct {
	ID    uint   `json:"ID"`
	Name  string `json:"Name"`
	Uniq  string `json:"Uniq"`
	Email string `json:"Email"`
	Role  string `json:"Role"`
	Phone string `json:"Phone"`
}

func IsLogin(c *gin.Context) (IsLoginUser, error) {
	// Get the client's token from the header
	tokenString := c.GetHeader("Authorization")
	tokenString = strings.Replace(tokenString, "Bearer ", "", 1)
	tokenString = strings.Replace(tokenString, "bearer ", "", 1)

	parts := strings.Split(tokenString, ".")
	payload, err := jwt.DecodeSegment(parts[1])
	if err != nil {
		fmt.Print("error")
	}
	var claims map[string]interface{}
	err = json.Unmarshal(payload, &claims)
	if err != nil {
		fmt.Print("error")
	}
	userID := claims["user_id"].(string)
	var ent IsLoginUser
	errEnt := database.DB.Model(entities.User{}).First(&ent, userID).Error
	if errEnt != nil {
		return ent, err
	}
	return ent, nil
}

func IsLoginOptional(c *gin.Context) (IsLoginUser, bool) {
	// Get the client's token from the header
	tokenString := c.GetHeader("Authorization")
	isLogin := false
	if tokenString != "" && strings.HasPrefix(tokenString, "Bearer ") {
		isLogin = true
	}

	var user IsLoginUser
	if isLogin {
		user, _ = IsLogin(c)
	}
	return user, isLogin
}
