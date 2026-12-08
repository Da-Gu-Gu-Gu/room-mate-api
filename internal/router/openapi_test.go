package router

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestOpenAPIRoutes(t *testing.T) {
	r := gin.New()
	registerSwagger(r)
	for path, status := range map[string]int{"/docs/": 307, "/docs/index.html": 200, "/docs/swagger-ui.css": 200} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status {
			t.Fatalf("%s returned %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/docs/doc.json", nil))
	if w.Code != 200 {
		t.Fatalf("Swagger document returned %d", w.Code)
	}
	var document struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}

	documented := make(map[string]bool)
	for path, item := range document.Paths {
		for method := range item {
			switch method {
			case "get", "put", "post", "delete", "options", "head", "patch", "trace":
				documented[strings.ToUpper(method)+" "+path] = true
			}
		}
	}

	engine := gin.New()
	registerRoutes(engine, nil, "", routeHandlers{})
	for _, route := range engine.Routes() {
		parts := strings.Split(route.Path, "/")
		for i, part := range parts {
			if name, ok := strings.CutPrefix(part, ":"); ok {
				parts[i] = "{" + name + "}"
			}
		}
		key := route.Method + " " + strings.Join(parts, "/")
		if !documented[key] {
			t.Errorf("missing OpenAPI operation for %s", key)
		}
		delete(documented, key)
	}
	for key := range documented {
		t.Errorf("OpenAPI operation has no registered route: %s", key)
	}
}
