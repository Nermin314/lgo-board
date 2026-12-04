// Package docs embeds the generated OpenAPI document served at /docs.
package docs

import _ "embed"

//go:generate go tool lgo-openapi generate -app .. -out openapi.json -title "Lanes API" -version 1.0.0 -server http://localhost:8000

// OpenAPI is the generated document.
//
//go:embed openapi.json
var OpenAPI []byte
