package parser

import (
	"regexp"
	"strings"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v2high "github.com/pb33f/libopenapi/datamodel/high/v2"
	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
)

// normalizeV3 converts an OpenAPI 3.x document model into the unified APISpec.
func normalizeV3(doc *libopenapi.DocumentModel[v3high.Document]) *APISpec {
	model := doc.Model
	spec := &APISpec{
		Title:   model.Info.Title,
		Version: model.Info.Version,
	}

	if model.Info.Description != "" {
		spec.Description = model.Info.Description
	}

	for _, s := range model.Servers {
		spec.Servers = append(spec.Servers, Server{
			URL:         s.URL,
			Description: s.Description,
		})
	}

	if model.Components != nil && model.Components.SecuritySchemes != nil {
		for pair := model.Components.SecuritySchemes.First(); pair != nil; pair = pair.Next() {
			name := pair.Key()
			scheme := pair.Value()
			sd := SecurityDef{Name: name}
			switch scheme.Type {
			case "apiKey":
				sd.Type = "apiKey"
				sd.In = scheme.In
				sd.ParamName = scheme.Name
			case "http":
				sd.Type = "http"
				sd.Scheme = scheme.Scheme
			}
			spec.SecurityDefs = append(spec.SecurityDefs, sd)
		}
	}

	resourceMap := make(map[string]*Resource)
	var resourceOrder []string

	if model.Paths != nil && model.Paths.PathItems != nil {
		for pair := model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			item := pair.Value()

			methods := map[string]*v3high.Operation{
				"GET":    item.Get,
				"POST":   item.Post,
				"PUT":    item.Put,
				"PATCH":  item.Patch,
				"DELETE": item.Delete,
			}

			var pathParams []Parameter
			for _, p := range item.Parameters {
				pathParams = append(pathParams, paramFromV3(p))
			}

			for method, op := range methods {
				if op == nil {
					continue
				}

				operation := Operation{
					ID:          toKebabCase(op.OperationId),
					Summary:     op.Summary,
					Description: op.Description,
					Method:      method,
					Path:        path,
				}
				if operation.ID == "" {
					operation.ID = generateOpID(method, path)
				}

				operation.Parameters = append(operation.Parameters, pathParams...)
				for _, p := range op.Parameters {
					operation.Parameters = append(operation.Parameters, paramFromV3(p))
				}

				if op.RequestBody != nil {
					rb := &RequestBody{
						Description: op.RequestBody.Description,
					}
					if op.RequestBody.Required != nil {
						rb.Required = *op.RequestBody.Required
					}
					if op.RequestBody.Content != nil {
						for _, ct := range []string{"application/json", "application/x-www-form-urlencoded"} {
							mediaType := op.RequestBody.Content.GetOrZero(ct)
							if mediaType != nil {
								rb.ContentType = ct
								if mediaType.Schema != nil {
									schema := mediaType.Schema.Schema()
									if schema != nil {
										rb.Properties = extractSchemaProperties(schema)
									}
								}
								break
							}
						}
					}
					if len(rb.Properties) > 0 || rb.ContentType != "" {
						operation.RequestBody = rb
					}
				}

				if op.Security != nil {
					for _, req := range op.Security {
						for reqPair := req.Requirements.First(); reqPair != nil; reqPair = reqPair.Next() {
							operation.Security = append(operation.Security, SecurityRequirement{
								SchemeName: reqPair.Key(),
								Scopes:     reqPair.Value(),
							})
						}
					}
				}

				tag := "default"
				if len(op.Tags) > 0 {
					tag = op.Tags[0]
				} else {
					tag = tagFromPath(path)
				}

				res, ok := resourceMap[tag]
				if !ok {
					res = &Resource{Name: tag}
					resourceMap[tag] = res
					resourceOrder = append(resourceOrder, tag)
				}
				res.Operations = append(res.Operations, operation)
			}
		}
	}

	for _, tag := range resourceOrder {
		spec.Resources = append(spec.Resources, *resourceMap[tag])
	}

	return spec
}

// normalizeV2 converts a Swagger 2.0 document model into the unified APISpec.
func normalizeV2(doc *libopenapi.DocumentModel[v2high.Swagger]) *APISpec {
	model := doc.Model
	spec := &APISpec{}

	if model.Info != nil {
		spec.Title = model.Info.Title
		spec.Version = model.Info.Version
		spec.Description = model.Info.Description
	}

	if model.Host != "" {
		scheme := "https"
		if len(model.Schemes) > 0 {
			scheme = model.Schemes[0]
		}
		serverURL := scheme + "://" + model.Host
		if model.BasePath != "" {
			serverURL += model.BasePath
		}
		spec.Servers = append(spec.Servers, Server{URL: serverURL})
	}

	if model.SecurityDefinitions != nil && model.SecurityDefinitions.Definitions != nil {
		for pair := model.SecurityDefinitions.Definitions.First(); pair != nil; pair = pair.Next() {
			name := pair.Key()
			scheme := pair.Value()
			sd := SecurityDef{Name: name}
			switch scheme.Type {
			case "apiKey":
				sd.Type = "apiKey"
				sd.In = scheme.In
				sd.ParamName = scheme.Name
			case "basic":
				sd.Type = "http"
				sd.Scheme = "basic"
			}
			spec.SecurityDefs = append(spec.SecurityDefs, sd)
		}
	}

	resourceMap := make(map[string]*Resource)
	var resourceOrder []string

	if model.Paths != nil && model.Paths.PathItems != nil {
		for pair := model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			item := pair.Value()

			methods := map[string]*v2high.Operation{
				"GET":    item.Get,
				"POST":   item.Post,
				"PUT":    item.Put,
				"PATCH":  item.Patch,
				"DELETE": item.Delete,
			}

			var pathParams []Parameter
			for _, p := range item.Parameters {
				pathParams = append(pathParams, paramFromV2(p))
			}

			for method, op := range methods {
				if op == nil {
					continue
				}

				operation := Operation{
					ID:          toKebabCase(op.OperationId),
					Summary:     op.Summary,
					Description: op.Description,
					Method:      method,
					Path:        path,
				}
				if operation.ID == "" {
					operation.ID = generateOpID(method, path)
				}

				operation.Parameters = append(operation.Parameters, pathParams...)

				for _, p := range op.Parameters {
					if p.In == "body" {
						rb := &RequestBody{
							Description: p.Description,
							Required:    p.Required != nil && *p.Required,
							ContentType: "application/json",
						}
						if p.Schema != nil {
							schema := p.Schema.Schema()
							if schema != nil {
								rb.Properties = extractSchemaProperties(schema)
							}
						}
						operation.RequestBody = rb
					} else {
						operation.Parameters = append(operation.Parameters, paramFromV2(p))
					}
				}

				for _, req := range op.Security {
					if req.Requirements != nil {
						for reqPair := req.Requirements.First(); reqPair != nil; reqPair = reqPair.Next() {
							operation.Security = append(operation.Security, SecurityRequirement{
								SchemeName: reqPair.Key(),
								Scopes:     reqPair.Value(),
							})
						}
					}
				}

				tag := "default"
				if len(op.Tags) > 0 {
					tag = op.Tags[0]
				} else {
					tag = tagFromPath(path)
				}

				res, ok := resourceMap[tag]
				if !ok {
					res = &Resource{Name: tag}
					resourceMap[tag] = res
					resourceOrder = append(resourceOrder, tag)
				}
				res.Operations = append(res.Operations, operation)
			}
		}
	}

	for _, tag := range resourceOrder {
		spec.Resources = append(spec.Resources, *resourceMap[tag])
	}

	return spec
}

func paramFromV3(p *v3high.Parameter) Parameter {
	param := Parameter{
		Name:        p.Name,
		In:          p.In,
		Description: p.Description,
		Required:    p.Required != nil && *p.Required,
	}

	if p.Schema != nil {
		schema := p.Schema.Schema()
		if schema != nil && len(schema.Type) > 0 {
			param.Type = schema.Type[0]
		}
		if schema != nil && schema.Default != nil {
			param.Default = schema.Default
		}
		if schema != nil {
			for _, e := range schema.Enum {
				param.Enum = append(param.Enum, e.Value)
			}
		}
	}

	return param
}

func paramFromV2(p *v2high.Parameter) Parameter {
	param := Parameter{
		Name:        p.Name,
		In:          p.In,
		Description: p.Description,
		Required:    p.Required != nil && *p.Required,
		Type:        p.Type,
	}

	if p.Default != nil {
		param.Default = p.Default.Value
	}

	for _, e := range p.Enum {
		param.Enum = append(param.Enum, e.Value)
	}

	return param
}

// extractSchemaProperties pulls top-level properties from a base.Schema.
func extractSchemaProperties(schema *base.Schema) []Property {
	var props []Property

	if schema.Properties == nil {
		return props
	}

	// Build required set
	requiredSet := make(map[string]bool)
	for _, r := range schema.Required {
		requiredSet[r] = true
	}

	for pair := schema.Properties.First(); pair != nil; pair = pair.Next() {
		name := pair.Key()
		proxy := pair.Value()

		prop := Property{
			Name:     name,
			Required: requiredSet[name],
		}

		if proxy != nil {
			s := proxy.Schema()
			if s != nil {
				if len(s.Type) > 0 {
					prop.Type = s.Type[0]
				}
				prop.Description = s.Description
				if s.Default != nil {
					prop.Default = s.Default
				}
				for _, e := range s.Enum {
					prop.Enum = append(prop.Enum, e.Value)
				}
			}
		}

		props = append(props, prop)
	}

	return props
}

// tagFromPath derives a resource group name from the URL path.
// E.g., "/ip/firewall/filter" -> "ip", "/rest/caps-man/access-list" -> "caps-man"
func tagFromPath(path string) string {
	// Strip common API prefixes
	path = strings.TrimPrefix(path, "/rest")
	path = strings.TrimPrefix(path, "/api")

	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return "default"
	}

	// Use first path segment, skip if it looks like a version (v1, v2, etc.)
	tag := parts[0]
	if len(parts) > 1 && (tag == "v1" || tag == "v2" || tag == "v3" || tag == "api") {
		tag = parts[1]
	}

	// Remove path parameter placeholders
	if strings.HasPrefix(tag, "{") {
		return "default"
	}

	return tag
}

var nonAlphaNum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func toKebabCase(s string) string {
	if s == "" {
		return ""
	}

	var result []byte
	for i, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '-')
			}
			result = append(result, c+32)
		} else {
			result = append(result, c)
		}
	}

	out := nonAlphaNum.ReplaceAllString(string(result), "-")
	return strings.Trim(out, "-")
}

func generateOpID(method, path string) string {
	path = strings.TrimPrefix(path, "/api/v1")
	path = strings.TrimPrefix(path, "/api/v2")
	path = strings.TrimPrefix(path, "/api/v2.0")
	path = strings.TrimPrefix(path, "/api/v3")
	path = strings.TrimPrefix(path, "/api")

	clean := regexp.MustCompile(`\{[^}]+\}`).ReplaceAllString(path, "")
	clean = nonAlphaNum.ReplaceAllString(clean, "-")
	clean = strings.Trim(clean, "-")

	return strings.ToLower(method) + "-" + clean
}
