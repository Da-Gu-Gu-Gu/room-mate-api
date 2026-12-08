// Package apidocs serves the API reference and its bundled Swagger UI assets.
package apidocs

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files/v2"
)

//go:embed swagger.yaml
var specification []byte

//go:embed index.html
var page []byte

func Register(r *gin.Engine) {
	r.GET("/docs", func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, "/docs/") })
	r.GET("/docs/", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", page) })
	r.GET("/docs/swagger.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", specification) })
	for _, asset := range []string{"swagger-ui.css", "swagger-ui-bundle.js"} {
		r.GET("/docs/"+asset, func(c *gin.Context) { c.FileFromFS(asset, http.FS(swaggerFiles.FS)) })
	}
}
