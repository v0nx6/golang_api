package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetRoute(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"massage": "gin rest APi is running",
		"status":  "succes",
	})
}
