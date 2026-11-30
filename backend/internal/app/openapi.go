package app

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"

	"github.com/labstack/echo/v5"
	"gopkg.in/yaml.v3"
)

//go:embed openapi.yaml
var openAPISpec []byte

var (
	publicSpecOnce sync.Once
	publicSpec     []byte
	publicSpecErr  error
)

func openAPISpecHandler() echo.HandlerFunc {
	return func(c *echo.Context) error {
		spec, err := publicOpenAPISpec()
		if err != nil {
			return c.String(500, "openapi contract unavailable")
		}
		return c.Blob(200, "application/yaml", spec)
	}
}

func publicOpenAPISpec() ([]byte, error) {
	publicSpecOnce.Do(func() {
		var document map[string]any
		if err := yaml.Unmarshal(openAPISpec, &document); err != nil {
			publicSpecErr = fmt.Errorf("parse embedded openapi spec: %w", err)
			return
		}
		paths, ok := document["paths"].(map[string]any)
		if !ok {
			publicSpecErr = fmt.Errorf("embedded openapi spec has no paths")
			return
		}
		for path := range paths {
			if path == "/admin" || strings.HasPrefix(path, "/admin/") {
				delete(paths, path)
			}
		}
		publicSpec, publicSpecErr = yaml.Marshal(document)
	})
	return publicSpec, publicSpecErr
}
