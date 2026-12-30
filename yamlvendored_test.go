package yamlvendored

import (
	"reflect"
	"strings"
	"testing"

	newyaml "go.yaml.in/yaml/v3"
	oldyaml "gopkg.in/yaml.v3"
)

type Config struct {
	Name    string            `yaml:"name"`
	Port    int               `yaml:"port"`
	Debug   bool              `yaml:"debug,omitempty"`
	Tags    []string          `yaml:"tags"`
	Labels  map[string]string `yaml:"labels"`
	Backend struct {
		URL     string `yaml:"url"`
		Retries int    `yaml:"retries"`
	} `yaml:"backend"`
}

const doc = `
defaults: &defaults
  url: http://localhost:8080
  retries: 3
name: demo
port: 8443
tags: [a, b]
labels:
  env: prod
backend:
  <<: *defaults
  retries: 5
`

func check(t *testing.T, c Config) {
	t.Helper()
	if c.Name != "demo" || c.Port != 8443 || !reflect.DeepEqual(c.Tags, []string{"a", "b"}) ||
		c.Labels["env"] != "prod" || c.Backend.URL != "http://localhost:8080" || c.Backend.Retries != 5 {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestBothImportPaths(t *testing.T) {
	for name, unmarshal := range map[string]func([]byte, any) error{
		"go.yaml.in/yaml/v3": newyaml.Unmarshal,
		"gopkg.in/yaml.v3":   oldyaml.Unmarshal,
	} {
		t.Run(name, func(t *testing.T) {
			var c Config
			if err := unmarshal([]byte(doc), &c); err != nil {
				t.Fatal(err)
			}
			check(t, c) // anchors, aliases and merge keys
		})
	}
}

func TestRoundTrip(t *testing.T) {
	var c Config
	if err := Unmarshal([]byte(doc), &c); err != nil {
		t.Fatal(err)
	}
	out, err := Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "debug:") {
		t.Fatal("omitempty not honoured")
	}
	var back Config
	if err := Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	check(t, back)
}

func TestNodeAPIPreservesComments(t *testing.T) {
	var n newyaml.Node
	if err := newyaml.Unmarshal([]byte("# keep me\nkey: value # inline\n"), &n); err != nil {
		t.Fatal(err)
	}
	out, err := newyaml.Marshal(&n)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "# keep me") || !strings.Contains(string(out), "# inline") {
		t.Fatalf("comments lost:\n%s", out)
	}
}

func TestStrictDecodeRejectsUnknownFields(t *testing.T) {
	dec := newyaml.NewDecoder(strings.NewReader("name: x\nbogus: 1\n"))
	dec.KnownFields(true)
	var c Config
	if err := dec.Decode(&c); err == nil {
		t.Fatal("expected error for unknown field")
	}
}
