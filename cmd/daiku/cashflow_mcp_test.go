package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/DaikuFi/daiku-cli/internal/cli"
	"github.com/DaikuFi/daiku-cli/internal/commands/portfolios"
	"github.com/DaikuFi/daiku-cli/internal/mcpserver"
	"github.com/DaikuFi/daiku-cli/internal/profiles"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type portfolioTokens struct{}

func (portfolioTokens) AccessToken(context.Context, string) (string, error) { return "test-token", nil }

func TestCashflowMCPTools(t *testing.T) {
	const base = "/api/v1/assets/ast_1/cashflows/cf_1/"
	requests := make(chan string, 8)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing bearer token")
		}
		if r.Method == "GET" {
			if r.URL.Path != base+"transaction-candidates/" || r.URL.Query().Get("side") != "cash_out" || r.URL.Query().Get("q") != "Rent & fee" {
				t.Errorf("query=%s", r.URL)
			}
			io.WriteString(w, `{"results":[],"households":[]}`)
			return
		}
		if r.URL.Path != base+"transaction-link/" {
			t.Errorf("path=%s", r.URL.Path)
		}
		if r.Method == "DELETE" {
			if r.URL.Query().Get("side") != "cash_out" {
				t.Error("missing side")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var body struct {
			Side      string
			Mode      string
			ExpenseID string `json:"expense_id"`
			Expense   struct{ Account, Household, Description string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Side != "cash_out" {
			t.Error("incorrect side")
		}
		if r.Method == "POST" && (body.Mode != "create" || body.Expense.Account != "acc_1" || body.Expense.Household != "hh_1" || body.Expense.Description != "Rent") {
			t.Errorf("create=%+v", body)
		}
		if r.Method == "PATCH" && (body.Mode != "existing" || body.ExpenseID != "exp_1") {
			t.Errorf("replace=%+v", body)
		}
		io.WriteString(w, `{"id":"cf_1","date":"2026-01-10","transaction_links":{"cash_out":{"id":"link_1","side":"cash_out","visibility":"visible"}}}`)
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
	module := portfolios.New(portfolios.GeneratedFactory(store, portfolioTokens{}, api.Client()))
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
	for _, tc := range []struct {
		name, method string
		args         map[string]any
	}{
		{"candidates", "GET", map[string]any{"q": "Rent & fee"}},
		{"link", "", map[string]any{"expense_id": "exp_1"}},
		{"link", "POST", map[string]any{"confirm": true, "household": "hh_1", "account": "acc_1", "description": "Rent"}},
		{"relink", "PATCH", map[string]any{"confirm": true, "yes": true, "expense_id": "exp_1"}},
		{"unlink", "DELETE", map[string]any{"confirm": true, "yes": true}},
	} {
		name := "assets_cashflows_" + tc.name
		if ro, ok := readOnly[name]; !ok || ro != (tc.method == "GET") {
			t.Fatalf("invalid metadata for %s", name)
		}
		tc.args["arguments"] = []string{"cf_1"}
		tc.args["asset"] = "ast_1"
		tc.args["side"] = "cash_out"
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: tc.args})
		if err != nil || result.IsError != (tc.method == "") {
			t.Fatalf("%s: %v, %+v", name, err, result)
		}
		if tc.method != "" {
			select {
			case method := <-requests:
				if method != tc.method {
					t.Fatalf("%s: got %s", name, method)
				}
			default:
				t.Fatalf("%s: missing request", name)
			}
		} else if len(requests) != 0 {
			t.Fatal("unconfirmed call reached API")
		}
	}
}
