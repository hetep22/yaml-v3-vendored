# yaml-v3-vendored

A Go module that pins YAML v3 under **both** of its import paths and vendors them into
`vendor/` so they build with no network access.

| Module | Version | Status | License |
|---|---|---|---|
| `go.yaml.in/yaml/v3` | v3.0.6 | Maintained successor, from the [YAML organization](https://github.com/yaml/go-yaml) | MIT + Apache-2.0 (`vendor/go.yaml.in/yaml/v3/LICENSE`, `NOTICE`) |
| `gopkg.in/yaml.v3` | v3.0.1 | Original, archived in 2025; still imported by lots of existing code | MIT + Apache-2.0 (`vendor/gopkg.in/yaml.v3/LICENSE`, `NOTICE`) |

Both expose the same API, so for new code just change the import path to `go.yaml.in/yaml/v3`.
(A `go.yaml.in/yaml/v4` also exists; it isn't included here.)

## Usage

```go
import yaml "go.yaml.in/yaml/v3"

var cfg Config
err := yaml.Unmarshal(data, &cfg)
```

## Build / test offline

```sh
GOFLAGS=-mod=vendor GOPROXY=off go test ./...
```

The tests decode with both import paths (including anchors, aliases and `<<` merge keys) and
cover marshal round trips, `omitempty`, comment-preserving edits through the `yaml.Node` API,
and strict decoding with `KnownFields(true)`.

## Updating

```sh
go get go.yaml.in/yaml/v3@latest
go mod tidy
go mod vendor
```
