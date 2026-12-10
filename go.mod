module github.com/RyazanovAlexander/gradus

go 1.27.4

// The npm packages, which ci-build installs into node_modules/, are no part of the module: one of
// them, flatted, ships Go code, which ./... would otherwise take into every Go check.
ignore ./node_modules

require (
	github.com/modelcontextprotocol/go-sdk v1.9.0
	go.yaml.in/yaml/v3 v3.0.6
)

require (
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.44.0 // indirect
	golang.org/x/time v0.15.0 // indirect
)
