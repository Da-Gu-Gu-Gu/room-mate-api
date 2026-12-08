package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"room-mate-api/internal/apiresponse"
	"time"
)

func GetHello() string {
	return "Hello, World!"
}

// @Summary Hello
// @ID Hello
// @Tags System
// @Produce json
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Router /hello [get]
func Hello(c *gin.Context) { apiresponse.Message(c, GetHello()) }

// @Summary Health Live
// @ID HealthLive
// @Tags System
// @Produce json
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Router /health/live [get]
func Liveness(c *gin.Context) { apiresponse.Message(c, "Alive") }

// @Summary Health Ready
// @ID HealthReady
// @Tags System
// @Produce json
// @Success 200 {object} apiresponse.SuccessResponse "Success (data is null)"
// @Failure 503 {object} apiresponse.ErrorResponse "Database unavailable (code 1019)"
// @Router /health/ready [get]
func Readiness(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		pool, err := db.DB()
		if err != nil || pool.PingContext(ctx) != nil {
			apiresponse.Error(c, apiresponse.CodeDatabaseUnavailable)
			return
		}
		apiresponse.Message(c, "Ready")
	}
}
