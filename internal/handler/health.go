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
