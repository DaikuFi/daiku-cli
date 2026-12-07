package recurring

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/DaikuFi/daiku-cli/internal/cli"
)

func TestValidationErrors(t *testing.T) {
	for _, tc := range []struct {
		name, body, message string
	}{
		{"missing account", `{"account":"An account is required."}`, "the recurring request is invalid: account: An account is required."},
		{"multiple fields", `{"day_of_month":["Must be between 1 and 31."],"amount":["Must be positive.","Use two decimals."]}`, "the recurring request is invalid: amount: Must be positive.; Use two decimals.; day_of_month: Must be between 1 and 31."},
		{"public envelope", `{"error":{"status_code":400,"message":"Invalid request.","errors":{"account":["An account is required."]}}}`, "Invalid request: account: An account is required."},
		{"general error", `{"non_field_errors":["Invalid schedule."]}`, "the recurring request is invalid: non_field_errors: Invalid schedule."},
		{"detail", `{"detail":"The occurrence cannot be confirmed."}`, "the recurring request is invalid: detail: The occurrence cannot be confirmed."},
		{"message only", `{"error":{"status_code":400,"message":"Invalid schedule.","errors":null}}`, "Invalid schedule."},
		{"malformed", `{"account":`, "the recurring request is invalid"},
		{"html", `<html>upstream diagnostics</html>`, "the recurring request is invalid"},
		{"empty", ``, "the recurring request is invalid"},
		{"null", `null`, "the recurring request is invalid"},
		{"unexpected shape", `{"account":{"debug":"private"},"traceback":"private"}`, "the recurring request is invalid"},
		{"empty messages", `{"account":["", "  "]}`, "the recurring request is invalid"},
		{"wrong envelope status", `{"error":{"status_code":500,"message":"private","errors":{"account":["private"]}}}`, "the recurring request is invalid"},
		{"controls", `{"account":["An\naccount\t is required.\u001b"]}`, "the recurring request is invalid: account: An account is required."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got *cli.Error
			if !errors.As(responseError(400, []byte(tc.body)), &got) {
				t.Fatal("expected typed CLI error")
			}
			if got.Code != "invalid_request" || got.ExitCode != cli.ExitUsage || got.Message != tc.message {
				t.Fatalf("error=%+v", got)
			}
			encoded, err := json.Marshal(got.Details)
			if err != nil || strings.Contains(string(encoded), "private") || strings.Contains(string(encoded), `\u001b`) {
				t.Fatalf("details=%s err=%v", encoded, err)
			}
		})
	}
}

func TestNonValidationResponsesKeepExistingBehavior(t *testing.T) {
	for _, code := range []int{200, 201, 204, 401, 403, 404, 409, 429, 500, 503} {
		got := responseError(code, []byte(`{"detail":"private server diagnostic"}`))
		want := status(code)
		if want == nil {
			if got != nil {
				t.Fatalf("status=%d error=%v", code, got)
			}
			continue
		}
		var typed *cli.Error
		if !errors.As(got, &typed) || *typed != *want.(*cli.Error) {
			t.Fatalf("status=%d got=%+v want=%+v", code, got, want)
		}
	}
}
