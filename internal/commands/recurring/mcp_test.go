package recurring

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/DaikuFi/daiku-cli/internal/agent"
	"github.com/DaikuFi/daiku-cli/internal/cli"
	"github.com/DaikuFi/daiku-cli/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type recurringExecutor struct{ api API }

func (e recurringExecutor) app(out, errOut io.Writer) *cli.App {
	return cli.New(
		cli.WithIO(strings.NewReader(""), out, errOut),
		cli.WithTerminalDetector(func(io.Writer) bool { return false }),
		cli.WithInteractiveDetector(func(io.Reader, io.Writer) bool { return false }),
		cli.WithModule(Module{Factory: func(context.Context) (API, error) { return e.api, nil }}),
	)
}

func (e recurringExecutor) Commands() []agent.Command {
	return e.app(io.Discard, io.Discard).Commands()
}

func (e recurringExecutor) Execute(_ context.Context, args []string) mcpserver.Execution {
	var out, errOut bytes.Buffer
	code := e.app(&out, &errOut).Run(args)
	return mcpserver.Execution{ExitCode: code, Stdout: out.Bytes(), Stderr: errOut.Bytes()}
}

func TestMCPRecurringCreateReturnsFieldValidation(t *testing.T) {
	api := testRecurringAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/households/hh_1/recurring/" {
			t.Errorf("request=%s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"account":"An account is required."}`)
	})
	server := mcpserver.New(recurringExecutor{api}, mcpserver.Options{AllowWrites: true})
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx, serverTransport) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		cancel()
		<-done
	})
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "recurring_create",
		Arguments: map[string]any{
			"household": "hh_1", "description": "Rent", "amount": "100", "currency": "USD",
			"frequency": "monthly", "type": "expense", "creation_mode": "confirm", "day": 5,
			"confirm": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(result.StructuredContent)
	if err != nil || !result.IsError || !strings.Contains(string(encoded), `"code":"invalid_request"`) || !strings.Contains(string(encoded), `"errors":{"account":["An account is required."]}`) {
		t.Fatalf("result=%+v structured=%s err=%v", result, encoded, err)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, "account: An account is required.") {
		t.Fatalf("content=%+v", result.Content)
	}
}
