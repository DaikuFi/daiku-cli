package recurring

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"unicode"

	"github.com/DaikuFi/daiku-cli/internal/cli"
)

// responseError exposes only validation responses, never arbitrary server bodies.
func responseError(code int, body []byte) error {
	if code != http.StatusBadRequest {
		return status(code)
	}
	err := &cli.Error{
		Code: "invalid_request", Message: "the recurring request is invalid",
		ExitCode: cli.ExitUsage, Details: map[string]any{"status": code},
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return err
	}
	// Support both DRF field errors and the public API error envelope.
	if raw, ok := fields["error"]; ok {
		var envelope struct {
			StatusCode int                        `json:"status_code"`
			Message    string                     `json:"message"`
			Errors     map[string]json.RawMessage `json:"errors"`
		}
		if json.Unmarshal(raw, &envelope) != nil || envelope.StatusCode != code {
			return err
		}
		fields = envelope.Errors
		if message := validationText(envelope.Message); message != "" {
			err.Message = message
		}
	}
	validation := map[string][]string{}
	for field, raw := range fields {
		// Limit output to the public recurring request fields and DRF's general
		// validation keys. Debug metadata is not part of the user-facing error.
		switch field {
		case "account", "amount", "category", "creation_mode", "currency", "day_of_month",
			"description", "destination_account", "frequency", "is_active", "month_of_year",
			"start_date", "transaction_type", "final_amount", "final_date", "final_to_amount",
			"until", "non_field_errors", "detail":
		default:
			continue
		}
		var messages []string
		if json.Unmarshal(raw, &messages) != nil {
			var message string
			if json.Unmarshal(raw, &message) != nil {
				continue
			}
			messages = []string{message}
		}
		for _, message := range messages {
			if message = validationText(message); message != "" {
				validation[field] = append(validation[field], message)
			}
		}
	}
	if len(validation) == 0 {
		return err
	}
	keys := make([]string, 0, len(validation))
	for field := range validation {
		keys = append(keys, field)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, field := range keys {
		parts = append(parts, field+": "+strings.Join(validation[field], "; "))
	}
	err.Message = strings.TrimSuffix(err.Message, ".") + ": " + strings.Join(parts, "; ")
	err.Details = map[string]any{"status": code, "errors": validation}
	return err
}

func validationText(value string) string {
	// Keep piped and terminal output on one line, without control sequences.
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)), " ")
}
