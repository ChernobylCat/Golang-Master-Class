package middleware

import (
	"fira.itohgero.com/constant"
	"fira.itohgero.com/handlers/json"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"strings"
)

func VerifyTokenMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the client's token from the header
		tokenString := c.GetHeader("Authorization")
		tokenString = strings.Replace(tokenString, "Bearer ", "", 1)
		tokenString = strings.Replace(tokenString, "bearer ", "", 1)

		// If the token is empty, return an error
		if tokenString == "" {
			json.NotVerify(c, constant.TokenNotFound)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// Parse Token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("API_SECRET")), nil
		})

		// If there was an error parsing the token, return an error
		if err != nil {
			json.NotVerify(c, constant.TokenNotVerify)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// If the token is invalid, return an error
		if !token.Valid {
			json.NotVerify(c, constant.TokenNotInValid)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Next()
	}
}
