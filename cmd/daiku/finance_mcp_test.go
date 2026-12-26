package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DaikuFi/daiku-cli/internal/cli"
	"github.com/DaikuFi/daiku-cli/internal/commands/catalog"
	"github.com/DaikuFi/daiku-cli/internal/mcpserver"
	"github.com/DaikuFi/daiku-cli/internal/profiles"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestFinanceToolsEndToEnd(t *testing.T) {
	requests := make(chan string, 10)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("no bearer")
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/finance/events/" && r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
			t.Error("missing event header")
		}
		if r.Method == "POST" {
			var payload struct{ Name string }
			if json.NewDecoder(r.Body).Decode(&payload) != nil || payload.Name != "Visa" {
				t.Error("lost typed body")
			}
		}
		requests <- r.Method + " " + r.URL.RequestURI()
		io.WriteString(w, `{"id":"card_1"}`)
	}))
	defer api.Close()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	store := profiles.Store{Path: filepath.Join(dir, "profiles.json")}
	if err := store.Save(profiles.Config{Current: "test", Profiles: map[string]profiles.Profile{"test": {APIURL: api.URL + "/api/v1/"}}}); err != nil {
		t.Fatal(err)
	}
	module := catalog.Finance{Module: catalog.New(store, portfolioTokens{}, api.Client())}
	executor := &commandExecutor{gate: make(chan struct{}, 1), newApp: func(ctx context.Context, in io.Reader, out, stderr io.Writer) *cli.App {
		return cli.New(cli.WithIO(in, out, stderr),
			cli.WithFlagDefault("household", func(context.Context) (string, error) { return "hh_default", nil }),
			cli.WithModule(module), cli.WithEnvironment(func(string) (string, bool) { return "", false }))
	}}
	ctx := t.Context()
	transport, clientTransport := mcp.NewInMemoryTransports()
	server := mcpserver.New(executor, mcpserver.Options{AllowWrites: true, Version: "test"})
	go server.Run(ctx, transport)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	readOnly := map[string]bool{}
	for _, tool := range tools.Tools {
		readOnly[tool.Name] = tool.Annotations.ReadOnlyHint
	}

	data, err := os.ReadFile("../../internal/commands/catalog/finance.json")
	if err != nil {
		t.Fatal(err)
	}
	var specs []struct{ Command, Method string }
	if json.Unmarshal(data, &specs) != nil || len(specs) < 131 {
		t.Fatal("missing finance metadata")
	}
	for _, spec := range specs {
		name := strings.NewReplacer(" ", "_", "-", "_").Replace(spec.Command)
		if read, ok := readOnly[name]; !ok || read != (spec.Method == "GET") {
			t.Errorf("missing or incorrect permissions for %s", name)
		}
	}
	for _, tc := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"cards_list", map[string]any{"household_pk": "hh_1"}, "GET /api/v1/households/hh_1/credit-cards/"},
		{"cards_get", map[string]any{"household_pk": "hh_1", "id": "../escape"}, ""},
		{"cards_create", map[string]any{"household_pk": "hh_1", "body": map[string]any{"name": "Visa"}}, ""},
		{"cards_create", map[string]any{"household_pk": "hh_1", "body": map[string]any{"name": "Visa", "primary_currency": "UYU", "limit_currency": "UYU", "cash_limit": "1000", "closing_day": 22, "shared_limit": true}, "confirm": true}, "POST /api/v1/households/hh_1/credit-cards/"},
		{"cards_create", map[string]any{"household_pk": "hh_1", "body": map[string]any{"name": "Visa"}, "confirm": true}, ""},
		{"events_create", map[string]any{"body": map[string]any{"name": "Visa", "participant": map[string]any{"name": "Ana"}, "starts_at": "2026-12-26T15:00:00Z", "closes_at": "2026-12-27T15:00:00Z", "zone": "UTC", "currency": "UYU"}, "confirm": true}, "POST /api/v1/finance/events/"},
		{"reports_annual", map[string]any{"household_pk": "hh_1", "include_future": 1, "tag": []string{"tag_a", "tag_b"}}, "GET /api/v1/households/hh_1/expenses/stats/annual/?include_future=1&tag=tag_a&tag=tag_b"},
	} {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		if err != nil || res.IsError != (tc.want == "") {
			t.Fatalf("%s: %v %+v", tc.name, err, res)
		}
		select {
		case actual := <-requests:
			if actual != tc.want {
				t.Fatalf("request=%q want %q", actual, tc.want)
			}
		default:
			if tc.want != "" {
				t.Fatal("missing request", tc.name)
			}
		}
	}
}
