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

// Error looks up both the HTTP status and public message using the application code.
func Error(c *gin.Context, code ErrorCode) {
	def, ok := catalog[code]
	if !ok {
		code = CodeInternalFailure
		def = catalog[code]
	}
	c.AbortWithStatusJSON(def.status, Envelope{Code: int(code), Message: def.message})
}
