package parser

// APISpec is the unified internal model for both OpenAPI 3.x and Swagger 2.0 specs.
type APISpec struct {
	Title        string
	Description  string
	Version      string
	Servers      []Server
	Resources    []Resource
	SecurityDefs []SecurityDef
}

type Server struct {
	URL         string
	Description string
}

type Resource struct {
	Name        string
	Description string
	Operations  []Operation
}

type Operation struct {
	ID          string
	Summary     string
	Description string
	Method      string
	Path        string
	Parameters  []Parameter
	RequestBody *RequestBody
	Security    []SecurityRequirement
}

type Parameter struct {
	Name        string
	In          string // path, query, header, cookie
	Description string
	Required    bool
	Type        string // string, integer, boolean, number, array
	Default     any
	Enum        []string
}

type RequestBody struct {
	Description string
	Required    bool
	ContentType string
	Properties  []Property
}

type Property struct {
	Name        string
	Type        string
	Description string
	Required    bool
	Default     any
	Enum        []string
}

type SecurityDef struct {
	Name      string
	Type      string // apiKey, http
	In        string // header, query
	ParamName string
	Scheme    string // bearer, basic
}

type SecurityRequirement struct {
	SchemeName string
	Scopes     []string
}
