package transactions

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/DaikuFi/daiku-cli/generated/daikuv1"
	"github.com/DaikuFi/daiku-cli/internal/cli"
	"github.com/spf13/cobra"
)

func (m Module) deleteSelection(preview bool) *cobra.Command {
	cmd := &cobra.Command{Use: "delete-all", Short: "Delete the exact set returned by transactions preview-delete"}
	var yes bool
	var selection string
	if preview {
		cmd.Use = "preview-delete"
		cmd.Short = "Preview all transactions to delete and return their selection fingerprint"
	} else {
		cmd.Flags().BoolVar(&yes, "yes", false, "confirm the previewed deletion")
		cmd.Flags().StringVar(&selection, "selection", "", "fingerprint returned by transactions preview-delete")
	}
	hh := requiredString(cmd, "household", "household ID")
	cmd.Args = cli.UsageArgs(cobra.NoArgs)
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if !preview && selection == "" {
			return usage("run transactions preview-delete and supply --selection")
		}
		s, e := service(cmd.Context(), m)
		if e != nil {
			return e
		}
		raw, e := s.List(cmd.Context(), *hh, &daikuv1.DaikuHouseholdsHouseholdPkExpensesGetParams{})
		if e != nil {
			return e
		}
		rows, ok := raw.([]daikuv1.Expense)
		if !ok {
			return safe("invalid_response", "expected an unpaginated transaction list")
		}
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			if row.Id == nil || *row.Id == "" {
				return safe("invalid_response", "missing transaction ID")
			}
			ids = append(ids, *row.Id)
		}
		sort.Strings(ids)
		sort.Slice(rows, func(i, j int) bool { return *rows[i].Id < *rows[j].Id })
		data, e := json.Marshal([]any{*hh, rows})
		if e != nil {
			return e
		}
		fingerprint := fmt.Sprintf("%x", sha256.Sum256(data))
		if preview {
			return printResult(cmd, map[string]any{"household": *hh, "count": len(ids), "ids": ids, "selection": fingerprint, "includes_transfer_peers": true})
		}
		if len(ids) == 0 || selection != fingerprint {
			return safe("selection_changed", "selection is empty or changed; preview again")
		}
		if e := confirm(cmd, yes, fmt.Sprintf(humanText(cmd, "Delete %d transactions and transfer peers in %s?", "¿Eliminar %d movimientos y sus contrapartes en %s?"), len(ids), *hh)); e != nil {
			return e
		}
		result, e := s.BulkDelete(cmd.Context(), *hh, ids)
		if e != nil {
			return e
		}
		return printResult(cmd, result)
	}
	return cmd
}
