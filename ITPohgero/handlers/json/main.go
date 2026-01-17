package json

import (
	"fira.itohgero.com/constant"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ResponseTokenAuth(c *gin.Context, authorize bool, message string, token string) {
	if authorize {
		Success(c, gin.H{
			"Authorize": authorize,
			"Message":   message,
			"Token":     token,
		})
	} else {
		Validation(c, gin.H{
			"Authorize": authorize,
			"Message":   message,
		})
	}
}

func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{
		"Status": gin.H{
			"Message": "success",
			"Code":    http.StatusOK,
		},
		"Results": data,
	})
}

func Validation(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{
		"Status": gin.H{
			"Message": "validation",
			"Code":    http.StatusBadRequest,
		},
		"Results": data,
	})
}

func Error(c *gin.Context, mes string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"Status": gin.H{
			"Message": "error",
			"Code":    http.StatusBadRequest,
		},
		"Message": mes,
	})
}

func IsSave(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Status": gin.H{
			"Message": "success",
			"Code":    http.StatusOK,
		},
		"Message": constant.Save,
	})
}
func IsNotSave(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Status": gin.H{
			"Message": "success but not save",
			"Code":    http.StatusOK,
		},
		"Message": constant.NotSave,
	})
}

func IsUpdate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Status": gin.H{
			"Message": "success",
			"Code":    http.StatusOK,
		},
		"Message": constant.Update,
	})
}

func IsDelete(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Status": gin.H{
			"Message": "success",
			"Code":    http.StatusOK,
		},
		"Message": constant.Delete,
	})
}

func NotVerify(c *gin.Context, mes string) {
	c.JSON(http.StatusUnauthorized, gin.H{
		"Status": gin.H{
			"Message": "Unauthorized",
			"Code":    http.StatusUnauthorized,
		},
		"Warning": "You do not have access to this endpoint",
		"Message": mes,
	})
}
