package app_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

var openAPIPending = map[string]bool{}

var openAPIExpectedErrors = map[string][]string{
	"get /admin/users":                              {"404", "429", "500"},
	"get /admin/users/{id}":                         {"404", "429", "500"},
	"post /admin/users/{id}/comp":                   {"400", "403", "404", "409", "429", "500"},
	"post /admin/users/{id}/comp/revoke":            {"400", "403", "404", "409", "429", "500"},
	"post /admin/users/{id}/quota/reset":            {"400", "403", "404", "409", "429", "500"},
	"post /admin/users/{id}/refund":                 {"400", "403", "404", "409", "429", "500"},
	"post /auth/challenge/resend":                   {"400", "429", "500", "503"},
	"post /auth/challenge/verify":                   {"400", "401", "403", "415", "429", "500"},
	"get /auth/csrf":                                {"401", "403", "429", "500"},
	"post /auth/login":                              {"400", "401", "403", "413", "415", "429", "500", "503"},
	"post /auth/logout":                             {"403", "429", "500"},
	"delete /auth/me":                               {"400", "401", "429", "500"},
	"get /auth/me":                                  {"401", "429", "500"},
	"post /auth/me/deletion":                        {"401", "403", "429", "500", "503"},
	"post /auth/password/forgot":                    {"400", "413", "429", "500"},
	"post /auth/password/reset":                     {"400", "401", "403", "415", "422", "429", "500"},
	"post /auth/refresh":                            {"401", "403", "429", "500"},
	"post /auth/register":                           {"400", "403", "409", "413", "415", "422", "429", "500"},
	"post /auth/step-up":                            {"400", "401", "403", "404", "429", "500", "503"},
	"post /auth/step-up/verify":                     {"400", "401", "403", "404", "429", "500"},
	"post /billing/cancel":                          {"400", "401", "403", "404", "429", "500", "503"},
	"post /billing/checkout":                        {"400", "401", "403", "409", "429", "500", "503"},
	"post /billing/portal":                          {"400", "401", "403", "404", "429", "500", "503"},
	"post /billing/refund":                          {"400", "401", "403", "409", "429", "500"},
	"get /campaigns":                                {"401", "403", "429", "500"},
	"post /campaigns":                               {"400", "401", "403", "429", "500"},
	"get /campaigns/invite/{code}":                  {"400", "401", "403", "404", "429", "500"},
	"post /campaigns/invite/{code}/preview":         {"400", "401", "403", "404", "429", "500"},
	"post /campaigns/join":                          {"400", "401", "403", "404", "409", "422", "429", "500"},
	"delete /campaigns/{id}":                        {"400", "401", "403", "404", "409", "429", "500"},
	"get /campaigns/{id}":                           {"400", "401", "403", "404", "429", "500"},
	"delete /campaigns/{id}/character":              {"400", "401", "403", "404", "409", "429", "500"},
	"put /campaigns/{id}/character":                 {"400", "401", "403", "404", "409", "422", "429", "500"},
	"get /campaigns/{id}/chat/messages":             {"400", "401", "403", "404", "429", "500"},
	"post /campaigns/{id}/invite/rotate":            {"400", "401", "403", "404", "409", "429", "500"},
	"post /campaigns/{id}/leave":                    {"400", "401", "403", "404", "409", "429", "500"},
	"post /campaigns/{id}/members/{userId}/demote":  {"400", "401", "403", "404", "409", "429", "500"},
	"post /campaigns/{id}/members/{userId}/promote": {"400", "401", "403", "404", "409", "429", "500"},
	"post /campaigns/{id}/members/{userId}/remove":  {"400", "401", "403", "404", "409", "429", "500"},
	"get /campaigns/{id}/npcs":                      {"400", "401", "403", "404", "429", "500"},
	"put /campaigns/{id}/npcs":                      {"400", "401", "403", "404", "409", "422", "429", "500"},
	"delete /campaigns/{id}/npcs/{sheetId}":         {"400", "401", "403", "404", "409", "429", "500"},
	"get /campaigns/{id}/npcs/{sheetId}":            {"400", "401", "403", "404", "429", "500"},
	"delete /campaigns/{id}/npcs/{sheetId}/reveal":  {"400", "401", "403", "404", "409", "429", "500"},
	"put /campaigns/{id}/npcs/{sheetId}/reveal":     {"400", "401", "403", "404", "409", "429", "500"},
	"delete /campaigns/{id}/password":               {"400", "401", "403", "404", "409", "429", "500"},
	"put /campaigns/{id}/password":                  {"400", "401", "403", "404", "409", "429", "500"},
	"get /campaigns/{id}/sheets":                    {"400", "401", "403", "404", "429", "500"},
	"get /campaigns/{id}/sheets/{sheetId}":          {"400", "401", "403", "404", "429", "500"},
	"post /funnel/home":                             {"400", "429", "500"},
	"post /generations":                             {"400", "401", "403", "404", "409", "429", "500", "503"},
	"get /generations/{id}":                         {"400", "401", "403", "404", "429", "500"},
	"post /generations/{id}/accept":                 {"400", "401", "403", "404", "409", "422", "429", "500"},
	"delete /generations/{id}":                      {"400", "401", "403", "404", "409", "429", "500"},
	"get /level-ups/{id}":                           {"401", "403", "404", "429", "500", "503"},
	"get /licenses":                                 {"500"},
	"delete /me/llm-consent":                        {"401", "403", "429", "500"},
	"put /me/llm-consent":                           {"400", "401", "403", "404", "429", "500"},
	"get /me/plan":                                  {"401", "403", "429", "500"},
	"post /feedback":                                {"400", "401", "403", "429", "500"},
	"post /realtime/ticket":                         {"401", "403", "429", "500"},
	"get /sheets":                                   {"401", "403", "404", "429", "500"},
	"post /sheets":                                  {"400", "401", "403", "404", "409", "422", "429", "500"},
	"post /sheets/import":                           {"400", "401", "403", "404", "409", "422", "429", "500"},
	"get /sheets/owned":                             {"400", "401", "403", "429", "500"},
	"delete /sheets/{id}":                           {"400", "401", "403", "404", "429", "500"},
	"get /sheets/{id}":                              {"400", "401", "403", "404", "429", "500"},
	"patch /sheets/{id}":                            {"400", "401", "403", "404", "409", "429", "500"},
	"get /sheets/{id}/campaigns":                    {"400", "401", "403", "404", "429", "500"},
	"post /sheets/{id}/duplicate":                   {"400", "401", "403", "404", "422", "429", "500"},
	"get /sheets/{id}/export":                       {"400", "401", "403", "404", "429", "500"},
	"put /sheets/{id}/layout":                       {"400", "401", "403", "404", "429", "500"},
	"post /sheets/{id}/level-up":                    {"400", "401", "403", "404", "409", "429", "500", "503"},
	"post /sheets/{id}/level-up/preview":            {"400", "401", "403", "404", "429", "500", "503"},
	"post /sheets/{id}/preview":                     {"400", "401", "403", "404", "429", "500"},
	"post /sheets/{id}/resets/{actionId}":           {"400", "401", "403", "404", "409", "429", "500"},
	"get /templates":                                {"401", "403", "429", "500"},
	"get /templates/{id}":                           {"400", "401", "403", "404", "429", "500"},
	"post /templates/{id}/preview":                  {"400", "401", "403", "404", "429", "500"},
}

func TestOpenAPIResponseContracts(t *testing.T) {
	_, raw := loadOpenAPI(t)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	components, ok := doc["components"].(map[string]any)
	require.True(t, ok)
	schemas, ok := components["schemas"].(map[string]any)
	require.True(t, ok)

	t.Run("Happy path: every referenced schema exists", func(t *testing.T) {
		refs := map[string]bool{}
		collectSchemaRefTargets(doc["paths"], refs)
		collectSchemaRefTargets(doc["components"], refs)
		for name := range refs {
			assert.Contains(t, schemas, name, "schema %q is referenced but missing", name)
		}
	})

	ops := openAPIOperations(doc)
	for key := range openAPIPending {
		if _, ok := ops[key]; !ok {
			t.Errorf("pending operation %q is not in the spec; remove it from the pending list", key)
		}
	}
	for key := range openAPIExpectedErrors {
		if _, ok := ops[key]; !ok {
			t.Errorf("expected errors reference unknown operation %q", key)
		}
	}

	seenIDs := map[string]string{}
	for key, op := range ops {
		id := openAPIOperationID(op)
		if id == "" {
			continue
		}
		if previous, ok := seenIDs[id]; ok {
			t.Errorf("operation %q reuses operationId %q from %q", key, id, previous)
			continue
		}
		seenIDs[id] = key
	}
	for key, op := range ops {
		pending := openAPIPending[key]
		typed := openAPITypedSuccess(doc, op) && openAPIDescriptiveSummary(key, op) && openAPIOperationID(op) != ""
		if pending {
			if typed {
				t.Errorf("operation %q is already typed; remove it from the pending list", key)
			}
			continue
		}

		if !openAPITypedSuccess(doc, op) {
			t.Errorf("operation %q needs a typed success response with real fields", key)
		}
		if !openAPIDescriptiveSummary(key, op) {
			t.Errorf("operation %q needs a descriptive summary", key)
		}
		if openAPIOperationID(op) == "" {
			t.Errorf("operation %q needs an operationId", key)
		}
		expected, ok := openAPIExpectedErrors[key]
		if !ok || len(expected) == 0 {
			t.Errorf("operation %q has no expected error codes in openAPIExpectedErrors", key)
			continue
		}
		declared := openAPIDeclaredErrors(op)
		if !sameCodeSet(declared, expected) {
			t.Errorf("operation %q declares errors %v, want %v", key, declared, expected)
		}
		for _, code := range expected {
			assert.Equal(t, "#/components/schemas/Error", openAPIErrorSchemaRef(op, code), "operation %q error %s must use the common Error schema", key, code)
		}
	}
}

func openAPIOperations(doc map[string]any) map[string]map[string]any {
	ops := map[string]map[string]any{}
	paths, _ := doc["paths"].(map[string]any)
	for path, rawPath := range paths {
		pathItem, ok := rawPath.(map[string]any)
		if !ok {
			continue
		}
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			op, ok := pathItem[method].(map[string]any)
			if !ok {
				continue
			}
			ops[method+" "+path] = op
		}
	}
	return ops
}

func openAPIDescriptiveSummary(key string, op map[string]any) bool {
	summary, _ := op["summary"].(string)
	summary = strings.TrimSpace(summary)
	return summary != "" && !strings.EqualFold(summary, key)
}

func openAPIOperationID(op map[string]any) string {
	id, _ := op["operationId"].(string)
	return strings.TrimSpace(id)
}

func openAPITypedSuccess(doc map[string]any, op map[string]any) bool {
	responses, _ := op["responses"].(map[string]any)
	for _, code := range []string{"200", "201", "202", "204"} {
		response, ok := responses[code].(map[string]any)
		if !ok {
			continue
		}
		if code == "204" {
			return true
		}
		content, ok := response["content"].(map[string]any)
		if !ok {
			return false
		}
		media, ok := content["application/json"].(map[string]any)
		if !ok {
			return false
		}
		schema, ok := media["schema"].(map[string]any)
		if !ok {
			return false
		}
		resolved := openAPIResolveSchema(doc, schema)
		if resolved == nil {
			return false
		}
		if properties, ok := resolved["properties"].(map[string]any); ok {
			if data, ok := properties["data"].(map[string]any); ok {
				return openAPISchemaHasFields(doc, data)
			}
			return len(properties) > 0
		}
		return false
	}
	return false
}

func openAPISchemaHasFields(doc map[string]any, schema map[string]any) bool {
	resolved := openAPIResolveSchema(doc, schema)
	if resolved == nil {
		return false
	}
	if properties, ok := resolved["properties"].(map[string]any); ok && len(properties) > 0 {
		return true
	}
	if values, ok := resolved["additionalProperties"].(map[string]any); ok && len(values) > 0 {
		return true
	}
	if resolved["type"] == "array" {
		items, ok := resolved["items"].(map[string]any)
		return ok && openAPISchemaHasFields(doc, items)
	}
	return false
}

func TestOpenAPIMapSchemasAreTypedButFreeFormIsNot(t *testing.T) {
	_, raw := loadOpenAPI(t)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	assert.True(t, openAPISchemaHasFields(doc, map[string]any{"$ref": "#/components/schemas/SheetEffects"}),
		"a map schema with typed additionalProperties counts as a real response")
	assert.False(t, openAPISchemaHasFields(doc, map[string]any{"$ref": "#/components/schemas/FreeForm"}),
		"the generic FreeForm escape hatch is not a typed response")
}

func openAPIResolveSchema(doc map[string]any, schema map[string]any) map[string]any {
	for range 10 {
		ref, ok := schema["$ref"].(string)
		if !ok {
			return schema
		}
		name := strings.TrimPrefix(ref, "#/components/schemas/")
		if name == ref {
			return nil
		}
		components, _ := doc["components"].(map[string]any)
		schemas, _ := components["schemas"].(map[string]any)
		next, ok := schemas[name].(map[string]any)
		if !ok {
			return nil
		}
		schema = next
	}
	return nil
}

func openAPIDeclaredErrors(op map[string]any) []string {
	responses, _ := op["responses"].(map[string]any)
	codes := make([]string, 0, len(responses))
	for code := range responses {
		if len(code) == 3 && (code[0] == '4' || code[0] == '5') {
			codes = append(codes, code)
		}
	}
	return codes
}

func openAPIErrorSchemaRef(op map[string]any, code string) string {
	responses, _ := op["responses"].(map[string]any)
	response, _ := responses[code].(map[string]any)
	content, _ := response["content"].(map[string]any)
	media, _ := content["application/json"].(map[string]any)
	schema, _ := media["schema"].(map[string]any)
	ref, _ := schema["$ref"].(string)
	return ref
}

func sameCodeSet(declared, expected []string) bool {
	if len(declared) != len(expected) {
		return false
	}
	set := make(map[string]bool, len(expected))
	for _, code := range expected {
		set[code] = true
	}
	for _, code := range declared {
		if !set[code] {
			return false
		}
	}
	return true
}
