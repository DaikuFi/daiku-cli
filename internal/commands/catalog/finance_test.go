package catalog

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

func TestFinanceRegistryMatchesPinnedAPI(t *testing.T) {
	data, err := os.ReadFile("../../../openapi/daiku-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Paths map[string]map[string]struct{ Parameters []struct{ Name string } }
	}
	if err := json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, a := range actions() {
		t.Run(a.Command, func(t *testing.T) {
			if seen[a.Command] {
				t.Fatal("duplicate command")
			}
			seen[a.Command] = true
			op, ok := contract.Paths["/api/v1/"+a.Path][strings.ToLower(a.Method)]
			if !ok {
				t.Fatal("route missing from pinned API")
			}
			var s jsonschema.Schema
			if err := json.Unmarshal(a.Schema, &s); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Resolve(nil); err != nil {
				t.Fatal(err)
			}
			for _, p := range op.Parameters {
				if s.Properties[p.Name] == nil {
					t.Errorf("missing %s", p.Name)
				}
			}
		})
	}
}
