// Package yamlvendored pins YAML v3 under both of its import paths and vendors
// them into ./vendor so they can be built offline:
//
//   - go.yaml.in/yaml/v3  the maintained successor (YAML organization)
//   - gopkg.in/yaml.v3    the original, archived in 2025; still imported by
//     lots of existing code
//
// Prefer go.yaml.in/yaml/v3 for new code; the API is the same.
package yamlvendored

import (
	yaml "go.yaml.in/yaml/v3"

	// Imported so the legacy path is vendored too.
	_ "gopkg.in/yaml.v3"
)

// Marshal encodes v as YAML using go.yaml.in/yaml/v3.
func Marshal(v any) ([]byte, error) { return yaml.Marshal(v) }

// Unmarshal decodes YAML into v using go.yaml.in/yaml/v3.
func Unmarshal(data []byte, v any) error { return yaml.Unmarshal(data, v) }
