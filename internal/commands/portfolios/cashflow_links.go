package portfolios

import (
	"strings"

	daikuv1 "github.com/DaikuFi/daiku-cli/generated/daikuv1"
	"github.com/spf13/cobra"
)

type cashflowTarget struct {
	asset, side string
}

func (t *cashflowTarget) flags(c *cobra.Command) {
	assetFlag(c, &t.asset)
	c.Flags().StringVar(&t.side, "side", "", "cash_in for contributions (expenses), cash_out for returns (income)")
	_ = c.MarkFlagRequired("side")
	c.PreRunE = func(_ *cobra.Command, args []string) error {
		if t.side != "cash_in" && t.side != "cash_out" {
			return usage("--side must be cash_in or cash_out")
		}
		if strings.TrimSpace(t.asset) == "" || strings.TrimSpace(args[0]) == "" {
			return usage("asset and cashflow IDs are required")
		}
		return nil
	}
}

func (m Module) cashflowCandidates() *cobra.Command {
	var t cashflowTarget
	var q string
	c := run("candidates <id>", "Find matching transactions for a cashflow before linking or creating one", cobra.ExactArgs(1), func(c *cobra.Command, args []string) error {
		s, err := m.service(c)
		if err != nil {
			return err
		}
		data, err := s.CashflowCandidates(c.Context(), t.asset, args[0], t.side, q)
		if err != nil {
			return err
		}
		return emitObject(c, data, "Cashflow candidates")
	})
	t.flags(c)
	c.Flags().StringVar(&q, "q", "", "filter transaction descriptions")
	return c
}

func (m Module) cashflowLink(replace bool) *cobra.Command {
	var t cashflowTarget
	var transaction, household, account, description string
	var yes bool
	name, action := "link", "Link a transaction to a cashflow"
	if replace {
		name, action = "relink", "Replace a cashflow link and keep the previous transaction"
	}
	c := run(name+" <id>", action+". Check candidates first. Use --expense-id or create with --household and --description", cobra.ExactArgs(1), func(c *cobra.Command, args []string) error {
		mode := daikuv1.Existing
		body := daikuv1.CashFlowLinkCommandRequest{Side: daikuv1.Side071Enum(t.side), Mode: &mode}
		if c.Flags().Changed("expense-id") {
			// The CLI can inject a default household. Existing transactions already
			// identify their household, so never send a creation payload here.
			if strings.TrimSpace(transaction) == "" || c.Flags().Changed("account") || c.Flags().Changed("description") {
				return usage("use a nonempty --expense-id without --account or --description")
			}
			body.ExpenseId = &transaction
		} else {
			if strings.TrimSpace(household) == "" || strings.TrimSpace(description) == "" {
				return usage("provide --expense-id or both --household and --description")
			}
			mode = daikuv1.Create
			body.Expense = &daikuv1.CashFlowLinkExpenseRequest{Household: household, Description: description}
			if c.Flags().Changed("account") {
				if strings.TrimSpace(account) == "" {
					return usage("--account requires an account ID")
				}
				body.Expense.Account = &account
			}
		}
		if replace {
			if err := confirm(c, yes, action+" ("+args[0]+", "+t.side+")."); err != nil {
				return err
			}
		}
		s, err := m.service(c)
		if err != nil {
			return err
		}
		data, err := s.CashflowLink(c.Context(), t.asset, args[0], body, replace)
		if err != nil {
			return err
		}
		return emitObject(c, data, "Cashflow")
	})
	t.flags(c)
	c.Flags().StringVar(&transaction, "expense-id", "", "existing transaction ID; copies its date, amount and currency to the cashflow")
	c.Flags().StringVar(&household, "household", "", "household ID for a new transaction using cashflow values")
	c.Flags().StringVar(&description, "description", "", "new transaction description")
	c.Flags().StringVar(&account, "account", "", "account ID to credit or debit for a new transaction")
	if replace {
		c.Flags().BoolVar(&yes, "yes", false, "required for non-interactive replacement after user confirmation")
	}
	return c
}

func (m Module) cashflowUnlink() *cobra.Command {
	var t cashflowTarget
	var yes bool
	c := run("unlink <id>", "Unlink a cashflow side and preserve both records and the account balance", cobra.ExactArgs(1), func(c *cobra.Command, args []string) error {
		if err := confirm(c, yes, "Unlink cashflow "+args[0]+" ("+t.side+")."); err != nil {
			return err
		}
		s, err := m.service(c)
		if err != nil {
			return err
		}
		if err = s.CashflowUnlink(c.Context(), t.asset, args[0], t.side); err != nil {
			return err
		}
		return emit(c, map[string]any{"id": args[0], "side": t.side, "unlinked": true}, "Cashflow %s unlinked.\n", args[0])
	})
	t.flags(c)
	c.Flags().BoolVar(&yes, "yes", false, "required for non-interactive unlinking after user confirmation")
	return c
}
