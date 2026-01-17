package utils

import (
	"fira.itohgero.com/constant"
	"fira.itohgero.com/handlers/json"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"os"
	"strconv"
	"time"
)

func CreateToken(c *gin.Context, userId uint, userEmail string, userRole string, userUniq string) string {

	id := strconv.FormatUint(uint64(userId), 10)
	/* create jwt token */
	claims := jwt.MapClaims{
		"id":         id,
		"user_id":    id,
		"user_email": userEmail,
		"role":       userRole,
		"uniq":       userUniq,
		"exp":        time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	/* make to string token */
	tokenString, err := token.SignedString([]byte(os.Getenv("API_SECRET")))

	/* internal server errors*/
	if err != nil {
		json.Error(c, constant.ErrServer)
	}
	return tokenString
}
