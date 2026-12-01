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
		pruneUnreferencedSchemas(document, paths)
		publicSpec, publicSpecErr = yaml.Marshal(document)
	})
	return publicSpec, publicSpecErr
}

func pruneUnreferencedSchemas(document map[string]any, paths map[string]any) {
	components, ok := document["components"].(map[string]any)
	if !ok {
		return
	}
	schemas, ok := components["schemas"].(map[string]any)
	if !ok {
		return
	}

	referenced := map[string]bool{}
	collectSchemaRefs(paths, referenced)
	for changed := true; changed; {
		changed = false
		for name := range referenced {
			schema, ok := schemas[name]
			if !ok {
				continue
			}
			before := len(referenced)
			collectSchemaRefs(schema, referenced)
			changed = changed || len(referenced) != before
		}
	}
	for name := range schemas {
		if !referenced[name] {
			delete(schemas, name)
		}
	}
	if len(schemas) == 0 {
		delete(components, "schemas")
	}
	if len(components) == 0 {
		delete(document, "components")
	}
}

const schemaRefPrefix = "#/components/schemas/"

func collectSchemaRefs(value any, referenced map[string]bool) {
	switch node := value.(type) {
	case map[string]any:
		for key, child := range node {
			if key == "$ref" {
				if ref, ok := child.(string); ok && strings.HasPrefix(ref, schemaRefPrefix) {
					name := strings.TrimPrefix(ref, schemaRefPrefix)
					if name != "" {
						referenced[name] = true
					}
				}
				continue
			}
			collectSchemaRefs(child, referenced)
		}
	case []any:
		for _, child := range node {
			collectSchemaRefs(child, referenced)
		}
	}
}
