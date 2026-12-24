package config

import (
	"strings"
	"testing"
)

const base = `
environment: production
public: {address: ":8080"}
backend_pools:
  - {id: app, targets: [{id: a, url: "https://app", enabled: true}]}
routes:
  - {id: api, enabled: true, path_prefix: /api, backend_pool: app}
`

func TestShippedConfigsAreValid(t *testing.T) {
	t.Setenv("EDGEFLOW_ADMIN_TOKEN_HASH", strings.Repeat("a", 64))
	for _, path := range []string{"../../edgeflow.yaml", "../../examples/edgeflow.yaml", "../../deploy/compose/gateway/edgeflow.yaml"} {
		if _, err := Load(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestParseRejectsUnsafeConfigs(t *testing.T) {
	cases := map[string]struct{ old, new, want string }{
		"plain http outside development": {"https://app", "http://app", "uses http outside development"},
		"unknown pool":                   {"backend_pool: app", "backend_pool: missing", "unknown backend pool"},
		"open admin without a token":     {"public:", "admin: {enabled: true, address: \":9090\"}\npublic:", "token_hash is required"},
		"misspelled key":                 {"path_prefix", "path_prefx", "not found"},
	}
	if _, err := Parse([]byte(base)); err != nil {
		t.Fatal(err)
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(strings.Replace(base, c.old, c.new, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}
