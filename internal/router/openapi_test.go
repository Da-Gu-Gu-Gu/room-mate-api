package router

import (
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/goccy/go-yaml"
)

func TestOpenAPIRoutes(t *testing.T) {
	spec, err := os.ReadFile("../apidocs/swagger.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(spec, &document); err != nil {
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
