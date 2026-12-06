// Package apiresponse defines the JSON contract shared by all API endpoints.
package apiresponse

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const CodeSuccess = 0

type Envelope struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Code: CodeSuccess, Data: data, Message: http.StatusText(status)})
}

func Message(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Envelope{Code: CodeSuccess, Message: message})
}

// Error uses the standard HTTP status number as the stable application error code.
func Error(c *gin.Context, status int, message string) {
	if message == "" || status == http.StatusInternalServerError {
		message = http.StatusText(status)
	}
	c.AbortWithStatusJSON(status, Envelope{Code: status, Message: message})
}
