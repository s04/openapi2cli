package parser

import (
	"strings"
	"testing"
)

func mustParse(t *testing.T, spec string) *APISpec {
	t.Helper()
	s, err := Parse([]byte(spec))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

func findOp(t *testing.T, s *APISpec, resource, id string) Operation {
	t.Helper()
	for _, r := range s.Resources {
		if r.Name != resource {
			continue
		}
		for _, op := range r.Operations {
			if op.ID == id {
				return op
			}
		}
	}
	t.Fatalf("operation %s/%s not found in %+v", resource, id, s.Resources)
	return Operation{}
}

func TestParseV3_PathLevelParamsAreMergedNotDuplicated(t *testing.T) {
	spec := mustParse(t, `
openapi: 3.0.0
info: {title: t, version: "1"}
servers: [{url: https://api.example.com/v1}]
paths:
  /things/{id}:
    parameters:
      - {name: id, in: path, required: true, description: from path, schema: {type: string}}
      - {name: verbose, in: query, schema: {type: boolean}}
    get:
      operationId: getThing
      tags: [things]
      parameters:
        - {name: id, in: path, required: true, description: from operation, schema: {type: integer}}
`)
	op := findOp(t, spec, "things", "get-thing")
	if len(op.Parameters) != 2 {
		t.Fatalf("want 2 params (id, verbose), got %d: %+v", len(op.Parameters), op.Parameters)
	}
	if op.Parameters[0].Name != "id" || op.Parameters[0].Description != "from operation" || op.Parameters[0].Type != "integer" {
		t.Errorf("operation-level parameter should override path-level one, got %+v", op.Parameters[0])
	}
	if op.Parameters[1].Name != "verbose" || op.Parameters[1].In != "query" {
		t.Errorf("path-level parameter should be kept, got %+v", op.Parameters[1])
	}
	if spec.Servers[0].URL != "https://api.example.com/v1" {
		t.Errorf("server = %q", spec.Servers[0].URL)
	}
}

func TestParseV3_UntaggedOperationsGroupByPath(t *testing.T) {
	spec := mustParse(t, `
openapi: 3.0.0
info: {title: t, version: "1"}
paths:
  /api/v1/interface/ethernet:
    get: {}
  /rest/ip/address:
    post:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [address]
              properties:
                address: {type: string}
                tags: {type: array, items: {type: string}}
`)
	op := findOp(t, spec, "interface", "get-interface-ethernet")
	if op.Method != "GET" {
		t.Errorf("method = %s", op.Method)
	}
	op = findOp(t, spec, "ip", "post-ip-address")
	if op.RequestBody == nil || len(op.RequestBody.Properties) != 2 {
		t.Fatalf("request body properties not extracted: %+v", op.RequestBody)
	}
	if !op.RequestBody.Properties[0].Required || op.RequestBody.Properties[1].Type != "array" {
		t.Errorf("properties = %+v", op.RequestBody.Properties)
	}
}

func TestParseV2_ServersAndBodyParam(t *testing.T) {
	withHost := mustParse(t, `
swagger: "2.0"
info: {title: t, version: "1"}
host: petstore.example.com
basePath: /v2
schemes: [http]
securityDefinitions:
  api_key: {type: apiKey, in: header, name: api_key}
paths:
  /pet:
    post:
      operationId: addPet
      tags: [pet]
      parameters:
        - in: body
          name: body
          required: true
          schema:
            type: object
            properties: {name: {type: string}}
        - {name: X-Trace, in: header, type: string}
`)
	if got := withHost.Servers[0].URL; got != "http://petstore.example.com/v2" {
		t.Errorf("server = %q", got)
	}
	if len(withHost.SecurityDefs) != 1 || withHost.SecurityDefs[0].ParamName != "api_key" {
		t.Errorf("security defs = %+v", withHost.SecurityDefs)
	}
	op := findOp(t, withHost, "pet", "add-pet")
	if op.RequestBody == nil || !op.RequestBody.Required || op.RequestBody.Properties[0].Name != "name" {
		t.Errorf("body param not converted to request body: %+v", op.RequestBody)
	}
	if len(op.Parameters) != 1 || op.Parameters[0].In != "header" {
		t.Errorf("non-body params = %+v", op.Parameters)
	}

	basePathOnly := mustParse(t, `
swagger: "2.0"
info: {title: t, version: "1"}
basePath: /api/v2
paths:
  /x: {get: {operationId: getX}}
`)
	if got := basePathOnly.Servers[0].URL; got != "/api/v2" {
		t.Errorf("relative server should be preserved for later resolution, got %q", got)
	}
}

func TestParse_Errors(t *testing.T) {
	if _, err := Parse([]byte("hello: world")); err == nil {
		t.Error("expected an error for a non-spec document")
	}
	if _, err := Parse([]byte(`{"openapi":"9.0.0","info":{"title":"t","version":"1"},"paths":{}}`)); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("expected unsupported version error, got %v", err)
	}
}

func TestFixMalformedRefs(t *testing.T) {
	in := []byte(`{"$ref": "#components/schemas/A"} $ref: '#components/schemas/B'`)
	out := string(fixMalformedRefs(in))
	if strings.Contains(out, "#components/") {
		t.Errorf("refs not fixed: %s", out)
	}
}

func TestMergeParams(t *testing.T) {
	path := []Parameter{{Name: "id", In: "path"}, {Name: "q", In: "query", Description: "path-level"}}
	op := []Parameter{{Name: "q", In: "query", Description: "op-level"}, {Name: "id", In: "query"}}
	got := mergeParams(path, op)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3 (id/path, q/query, id/query)", len(got))
	}
	if got[1].Description != "op-level" {
		t.Errorf("operation param should win: %+v", got[1])
	}
}

func TestToKebabCaseAndGenerateOpID(t *testing.T) {
	cases := map[string]string{"getPetById": "get-pet-by-id", "find_pets": "find-pets", "GET-x": "g-e-t-x", "": ""}
	for in, want := range cases {
		if got := toKebabCase(in); got != want {
			t.Errorf("toKebabCase(%q) = %q, want %q", in, got, want)
		}
	}
	if got := generateOpID("DELETE", "/api/v2.0/pool/{id}/dataset"); got != "delete-pool-dataset" {
		t.Errorf("generateOpID = %q", got)
	}
	if got := tagFromPath("/api/v1/{id}/x"); got != "default" {
		t.Errorf("tagFromPath = %q", got)
	}
}
