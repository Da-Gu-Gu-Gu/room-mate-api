package apidocs

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDocsFiles(t *testing.T) {
	r := gin.New()
	r.RedirectTrailingSlash = false
	Register(r)
	for path, marker := range map[string]string{
		"/docs/": "SwaggerUIBundle(", "/docs/swagger.yaml": "swagger: \"2.0\"",
		"/docs/swagger-ui-bundle.js": "SwaggerUIBundle", "/docs/swagger-ui.css": ".swagger-ui",
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), marker) {
			t.Errorf("missing documentation at %s (HTTP %d)", path, w.Code)
		}
	}
}
