package validation

import (
	"errors"
	"fira.itohgero.com/constant"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"net/http"
	"strings"
)

type ErrorMsg struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func GetErrorMsg(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return constant.Required
	case "lte":
		return constant.Lte + fe.Param()
	case "gte":
		return constant.Gte + fe.Param()
	case "min":
		return constant.Min + " " + fe.Param() + " character"
	case "max":
		return constant.Max + " " + fe.Param() + " character"
	case "numeric":
		return constant.Numeric
	case "e164":
		return constant.PhoneNumber
	case "email":
		return constant.Email
	case "alpha":
		return constant.Alpha
	case "base64":
		return constant.Base64
	}
	return "Unknown error"
}

func Error(c *gin.Context, err error) bool {
	if err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			out := make([]ErrorMsg, len(ve))
			for i, fe := range ve {
				out[i] = ErrorMsg{strings.ToLower(fe.Field()), GetErrorMsg(fe)}
			}
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"status": gin.H{
					"message": "error",
					"code":    http.StatusBadRequest,
				},
				"errors": out,
			})
			return true
		}
	}
	return false
}
