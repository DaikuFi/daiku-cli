# Daiku command reference

Generated from `daiku commands --agent`; do not edit by hand. Live introspection wins if this reference differs.

## `daiku account-groups create`

Create account group

Usage: `daiku account-groups create`

Flags:

- `--emoji` (string): emoji
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string) (required): name
- `--sort-order` (int): sort order

## `daiku account-groups delete`

Delete account group

Usage: `daiku account-groups delete <resource>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku account-groups list`

List account groups

Usage: `daiku account-groups list`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku account-groups reorder`

Reorder account groups

Usage: `daiku account-groups reorder`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--id` (stringSlice): resource IDs in desired order

## `daiku account-groups update`

Update account group

Usage: `daiku account-groups update <resource>`

Flags:

- `--emoji` (string): emoji
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string): name
- `--sort-order` (int): sort order

## `daiku accounts adjust`

Adjust an account balance

Usage: `daiku accounts adjust <account>`

Flags:

- `--date` (string): adjustment date
- `--household` (string): household ID (defaults to the selected household)
- `--note` (string): adjustment note
- `--target-balance` (string) (required): target balance
- `--yes` (bool): skip the interactive confirmation

## `daiku accounts archive`

Archive an account

Usage: `daiku accounts archive <account>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku accounts bulk-create`

Create multiple accounts in the selected household.

Usage: `daiku accounts bulk-create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku accounts create`

Create an account

Usage: `daiku accounts create`

Flags:

- `--account-holder` (string): account holder
- `--account-number` (string): account number
- `--currency` (string): currency
- `--emoji` (string): emoji
- `--group` (string): account group ID
- `--household` (string): household ID (defaults to the selected household)
- `--institution` (string): institution ID
- `--is-default` (bool): make this the default account
- `--name` (string) (required): account name
- `--opening-balance` (string): opening balance
- `--sort-order` (int): sort order
- `--type` (string): account type: checking, savings, credit_card, loan, investment, cash, other

## `daiku accounts delete`

Remove an unused account or archive one with history. Select a new default first.

Usage: `daiku accounts delete`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku accounts link`

Create a portfolio asset linked to the account balance.

Usage: `daiku accounts link`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku accounts link-existing`

Link an existing same-currency asset. Its valuation will be updated to match this account.

Usage: `daiku accounts link-existing`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku accounts list`

List accounts

Usage: `daiku accounts list`

Flags:

- `--archived` (string): include archived accounts: true or all
- `--household` (string): household ID (defaults to the selected household)

## `daiku accounts move-link`

Move a linked account asset to another bucket.

Usage: `daiku accounts move-link`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku accounts reorder`

Reorder accounts

Usage: `daiku accounts reorder`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--id` (stringSlice): resource IDs in desired order

## `daiku accounts unarchive`

Unarchive an account

Usage: `daiku accounts unarchive <account>`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku accounts unlink`

Unlink the account. An asset created by linking may be deleted.

Usage: `daiku accounts unlink`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku accounts update`

Update an account

Usage: `daiku accounts update <account>`

Flags:

- `--account-holder` (string): account holder
- `--account-number` (string): account number
- `--clear-group` (bool): clear the account group
- `--clear-institution` (bool): clear the institution
- `--currency` (string): currency
- `--emoji` (string): emoji
- `--group` (string): account group ID
- `--household` (string): household ID (defaults to the selected household)
- `--institution` (string): institution ID
- `--is-default` (bool): make this the default account
- `--name` (string): account name
- `--opening-balance` (string): opening balance
- `--sort-order` (int): sort order
- `--type` (string): account type: checking, savings, credit_card, loan, investment, cash, other

## `daiku assets archive`

Archive the selected asset while keeping its history.

Usage: `daiku assets archive`

Flags:

- `--bucket` (string) (required): bucket pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku assets cashflows candidates`

Find matching transactions for a cashflow before linking or creating one

Usage: `daiku assets cashflows candidates <id>`

Flags:

- `--asset` (string) (required): asset ID
- `--q` (string): filter transaction descriptions
- `--side` (string) (required): cash_in for contributions (expenses), cash_out for returns (income)

## `daiku assets cashflows create`

Create a cashflow

Usage: `daiku assets cashflows create`

Flags:

- `--asset` (string) (required): asset ID
- `--cash-in` (string): cash in amount
- `--cash-in-currency` (string): cash in currency
- `--cash-out` (string): cash out amount
- `--cash-out-currency` (string): cash out currency
- `--date` (string) (required): date (YYYY-MM-DD)
- `--notes` (string): notes

## `daiku assets cashflows delete`

Delete a cashflow

Usage: `daiku assets cashflows delete <id>`

Flags:

- `--asset` (string) (required): asset ID
- `--yes` (bool): skip the interactive confirmation

## `daiku assets cashflows link`

Link a transaction to a cashflow. Check candidates first. Use --expense-id or create with --household and --description

Usage: `daiku assets cashflows link <id>`

Flags:

- `--account` (string): account ID to credit or debit for a new transaction
- `--asset` (string) (required): asset ID
- `--description` (string): new transaction description
- `--expense-id` (string): existing transaction ID; copies its date, amount and currency to the cashflow
- `--household` (string): household ID for a new transaction using cashflow values
- `--side` (string) (required): cash_in for contributions (expenses), cash_out for returns (income)

## `daiku assets cashflows list`

List cashflows, including transaction links

Usage: `daiku assets cashflows list`

Flags:

- `--asset` (string) (required): asset ID

## `daiku assets cashflows relink`

Replace a cashflow link and keep the previous transaction. Check candidates first. Use --expense-id or create with --household and --description

Usage: `daiku assets cashflows relink <id>`

Flags:

- `--account` (string): account ID to credit or debit for a new transaction
- `--asset` (string) (required): asset ID
- `--description` (string): new transaction description
- `--expense-id` (string): existing transaction ID; copies its date, amount and currency to the cashflow
- `--household` (string): household ID for a new transaction using cashflow values
- `--side` (string) (required): cash_in for contributions (expenses), cash_out for returns (income)
- `--yes` (bool): required for non-interactive replacement after user confirmation

## `daiku assets cashflows unlink`

Unlink a cashflow side and preserve both records and the account balance

Usage: `daiku assets cashflows unlink <id>`

Flags:

- `--asset` (string) (required): asset ID
- `--side` (string) (required): cash_in for contributions (expenses), cash_out for returns (income)
- `--yes` (bool): required for non-interactive unlinking after user confirmation

## `daiku assets cashflows update`

Update a cashflow

Usage: `daiku assets cashflows update <id>`

Flags:

- `--asset` (string) (required): asset ID
- `--cash-in` (string): cash in amount
- `--cash-in-currency` (string): cash in currency
- `--cash-out` (string): cash out amount
- `--cash-out-currency` (string): cash out currency
- `--clear-cash-in` (bool): clear cash in amount
- `--clear-cash-in-currency` (bool): clear cash in currency
- `--clear-cash-out` (bool): clear cash out amount
- `--clear-cash-out-currency` (bool): clear cash out currency
- `--date` (string): date (YYYY-MM-DD)
- `--notes` (string): notes

## `daiku assets create`

Create an asset

Usage: `daiku assets create`

Flags:

- `--bucket` (string) (required): bucket ID
- `--currency` (string): ISO currency supported by Daiku
- `--current-value` (string): current value (sent verbatim to Daiku)
- `--exclude-from-projections` (bool): exclude from projections
- `--institution` (string): institution ID
- `--last-price-update` (string): last price update (RFC3339)
- `--liability` (bool): mark as liability
- `--name` (string) (required): asset name
- `--notes` (string): notes
- `--price-per-unit` (string): price per unit
- `--quantity` (string): quantity
- `--ticker` (string): ticker symbol
- `--type` (string) (required): asset type: checking, savings, brokerage, stock, etf, mutual_fund, bond, crypto_wallet, crypto_exchange, property, vehicle, loan, mortgage, credit_card, other

## `daiku assets delete`

Delete an asset

Usage: `daiku assets delete <id>`

Flags:

- `--bucket` (string) (required): bucket ID
- `--yes` (bool): skip the interactive confirmation

## `daiku assets destinations`

List eligible destinations before moving this asset.

Usage: `daiku assets destinations`

Flags:

- `--id` (string) (required): id

## `daiku assets linkable`

List assets eligible for account linking.

Usage: `daiku assets linkable`

Flags:

- `--exclude-account` (string): exclude account

## `daiku assets list`

List assets

Usage: `daiku assets list`

Flags:

- `--archived` (string): true for archived, all for both
- `--bucket` (string) (required): bucket ID

## `daiku assets move`

Move an asset to a different portfolio while keeping its history.

Usage: `daiku assets move`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku assets returns`

Calculate historical returns on an asset.

Usage: `daiku assets returns`

Flags:

- `--id` (string) (required): id

## `daiku assets unarchive`

Unarchive the selected asset while keeping its history.

Usage: `daiku assets unarchive`

Flags:

- `--bucket` (string) (required): bucket pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku assets update`

Update an asset

Usage: `daiku assets update <id>`

Flags:

- `--bucket` (string) (required): bucket ID
- `--clear-last-price-update` (bool): clear last price update
- `--clear-price-per-unit` (bool): clear price per unit
- `--clear-quantity` (bool): clear quantity
- `--clear-ticker` (bool): clear ticker symbol
- `--currency` (string): ISO currency supported by Daiku
- `--current-value` (string): current value (sent verbatim to Daiku)
- `--exclude-from-projections` (bool): exclude from projections
- `--institution` (string): institution ID
- `--last-price-update` (string): last price update (RFC3339)
- `--liability` (bool): mark as liability
- `--name` (string): asset name
- `--notes` (string): notes
- `--price-per-unit` (string): price per unit
- `--quantity` (string): quantity
- `--ticker` (string): ticker symbol
- `--type` (string): asset type: checking, savings, brokerage, stock, etf, mutual_fund, bond, crypto_wallet, crypto_exchange, property, vehicle, loan, mortgage, credit_card, other

## `daiku assets value-days`

Page through daily asset valuations.

Usage: `daiku assets value-days`

Flags:

- `--cursor` (string): cursor
- `--id` (string) (required): id
- `--limit` (int): limit

## `daiku assets value-history create`

Create a value-history point

Usage: `daiku assets value-history create`

Flags:

- `--asset` (string) (required): asset ID
- `--currency` (string): ISO currency supported by Daiku
- `--date` (string) (required): date (YYYY-MM-DD)
- `--notes` (string): notes
- `--quantity` (string): recorded quantity
- `--value` (string): recorded value

## `daiku assets value-history delete`

Delete a value-history point

Usage: `daiku assets value-history delete <id>`

Flags:

- `--asset` (string) (required): asset ID
- `--yes` (bool): skip the interactive confirmation

## `daiku assets value-history list`

List value history

Usage: `daiku assets value-history list`

Flags:

- `--asset` (string) (required): asset ID

## `daiku assets value-history update`

Update a value-history point

Usage: `daiku assets value-history update <id>`

Flags:

- `--asset` (string) (required): asset ID
- `--clear-quantity` (bool): clear recorded quantity
- `--currency` (string): ISO currency supported by Daiku
- `--date` (string): date (YYYY-MM-DD)
- `--notes` (string): notes
- `--quantity` (string): recorded quantity
- `--value` (string): recorded value

## `daiku assets value-series`

Read the asset valuation curve.

Usage: `daiku assets value-series`

Flags:

- `--id` (string) (required): id
- `--period` (int): period

## `daiku auth login`

Sign in using OAuth

Usage: `daiku auth login`

## `daiku auth logout`

Revoke and remove credentials

Usage: `daiku auth logout`

Flags:

- `--local-only` (bool): remove local credentials without revoking the token
- `--yes` (bool): skip the interactive confirmation

## `daiku auth status`

Show authentication status

Usage: `daiku auth status`

## `daiku bcu currencies`

List available BCU currencies.

Usage: `daiku bcu currencies`

## `daiku bcu quote`

Read a BCU quote for a currency and date.

Usage: `daiku bcu quote`

Flags:

- `--criterion` (string): criterion
- `--currency` (string) (required): currency
- `--date` (string) (required): date
- `--expressed-as` (string): expressed as
- `--fallback` (string): fallback
- `--rate` (string): rate

## `daiku budgets`

Inspect budget summaries and manage budget rules

Usage: `daiku budgets`

## `daiku budgets planned`

Show planned budgets for a year

Usage: `daiku budgets planned`

Flags:

- `--currency` (string): ISO currency supported by Daiku
- `--household` (string): household ID (defaults to the selected household)
- `--year` (int): calendar year

## `daiku budgets rules create`

Create a category budget rule

Usage: `daiku budgets rules create`

Flags:

- `--amount` (string) (required): budget amount
- `--category` (string) (required): category ID
- `--currency` (string) (required): ISO currency supported by Daiku
- `--household` (string): household ID (defaults to the selected household)
- `--month` (int): month (required for month scope)
- `--scope` (string) (required): scope: monthly, yearly or month
- `--year` (int): pinned year (required for month scope)

## `daiku budgets rules delete`

Delete a category budget rule

Usage: `daiku budgets rules delete <id>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku budgets rules list`

List category budget rules

Usage: `daiku budgets rules list`

Flags:

- `--category` (string): category ID
- `--household` (string): household ID (defaults to the selected household)
- `--scope` (string): budget scope
- `--year` (int): year

## `daiku budgets rules update`

Update a category budget rule

Usage: `daiku budgets rules update <id>`

Flags:

- `--amount` (string): budget amount
- `--category` (string): category ID
- `--clear-month` (bool): clear the pinned month
- `--clear-year` (bool): clear the pinned year
- `--currency` (string): ISO currency supported by Daiku
- `--household` (string): household ID (defaults to the selected household)
- `--month` (int): month (required for month scope)
- `--scope` (string): scope: monthly, yearly or month
- `--year` (int): pinned year (required for month scope)

## `daiku budgets suggestions`

Show budget suggestions for a month

Usage: `daiku budgets suggestions`

Flags:

- `--currency` (string): ISO currency supported by Daiku
- `--household` (string): household ID (defaults to the selected household)
- `--month` (int): month (1-12)
- `--year` (int): calendar year

## `daiku budgets summary`

Show a monthly budget summary

Usage: `daiku budgets summary`

Flags:

- `--currency` (string): ISO currency supported by Daiku
- `--household` (string): household ID (defaults to the selected household)
- `--include-future` (bool): include scheduled transactions
- `--month` (int): month (1-12)
- `--top` (string): number of categories
- `--year` (int): calendar year

## `daiku captures confirm`

Confirm a reviewed email capture and record its transaction.

Usage: `daiku captures confirm`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku captures discard`

Discard the reviewed email capture at the given revision.

Usage: `daiku captures discard`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku captures get`

Get transactions captured from email.

Usage: `daiku captures get`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id

## `daiku captures list`

List transactions captured from email.

Usage: `daiku captures list`

Flags:

- `--household` (string): household pk

## `daiku captures update`

Update transactions captured from email.

Usage: `daiku captures update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku cards archive`

Archive the card and related accounts, retaining transactions.

Usage: `daiku cards archive`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku cards create`

Create credit cards with balances, cycles and limits.

Usage: `daiku cards create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku cards delete`

Permanently delete an eligible empty card.

Usage: `daiku cards delete`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku cards get`

Get credit cards with balances, cycles and limits.

Usage: `daiku cards get`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id

## `daiku cards list`

List credit cards with balances, cycles and limits.

Usage: `daiku cards list`

Flags:

- `--household` (string): household pk

## `daiku cards restore`

Restore a previously archived card and its accounts.

Usage: `daiku cards restore`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku cards update`

Update credit cards with balances, cycles and limits.

Usage: `daiku cards update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku categories archive`

Archive the selected category while keeping its history.

Usage: `daiku categories archive`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku categories bulk-create`

Create multiple categories in the selected household.

Usage: `daiku categories bulk-create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku categories copy`

Copy categories from another household.

Usage: `daiku categories copy`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku categories create`

Create category

Usage: `daiku categories create`

Flags:

- `--applies-to` (string): all, income or expense
- `--default-account` (string): default account ID
- `--emoji` (string): emoji
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string) (required): name
- `--parent` (string): parent category ID
- `--sort-order` (int): sort order

## `daiku categories delete`

Delete category

Usage: `daiku categories delete <resource>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku categories list`

List categories

Usage: `daiku categories list`

Flags:

- `--archived` (string): true for archived, all for both
- `--household` (string): household ID (defaults to the selected household)

## `daiku categories move`

Move a category subtree and transactions between households. Run dry_run first.

Usage: `daiku categories move`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku categories move-status`

Check progress of a category move between households.

Usage: `daiku categories move-status`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id

## `daiku categories reorder`

Reorder categories

Usage: `daiku categories reorder`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--id` (stringSlice): resource IDs in desired order

## `daiku categories unarchive`

Unarchive the selected category while keeping its history.

Usage: `daiku categories unarchive`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku categories update`

Update category

Usage: `daiku categories update <resource>`

Flags:

- `--applies-to` (string): all, income or expense
- `--clear-parent` (bool): clear the parent category
- `--default-account` (string): default account ID
- `--emoji` (string): emoji
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string): name
- `--parent` (string): parent category ID
- `--sort-order` (int): sort order

## `daiku category-rules create`

Create category rules.

Usage: `daiku category-rules create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku category-rules delete`

Delete category rules.

Usage: `daiku category-rules delete`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku category-rules list`

List category rules.

Usage: `daiku category-rules list`

Flags:

- `--household` (string): household pk

## `daiku category-rules update`

Update category rules.

Usage: `daiku category-rules update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku commands`

List machine-readable command metadata

Usage: `daiku commands`

## `daiku completion bash`

Generate the autocompletion script for bash

Usage: `daiku completion bash`

Flags:

- `--no-descriptions` (bool): disable completion descriptions

## `daiku completion fish`

Generate the autocompletion script for fish

Usage: `daiku completion fish`

Flags:

- `--no-descriptions` (bool): disable completion descriptions

## `daiku completion powershell`

Generate the autocompletion script for powershell

Usage: `daiku completion powershell`

Flags:

- `--no-descriptions` (bool): disable completion descriptions

## `daiku completion zsh`

Generate the autocompletion script for zsh

Usage: `daiku completion zsh`

Flags:

- `--no-descriptions` (bool): disable completion descriptions

## `daiku connections list`

List active portfolio connection IDs and refresh status.

Usage: `daiku connections list`

Flags:

- `--portfolio` (string) (required): portfolio pk

## `daiku connections refresh`

Refresh holdings from an existing authorized connection.

Usage: `daiku connections refresh`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--portfolio` (string) (required): portfolio pk
- `--yes` (bool): confirm the requested write

## `daiku doctor`

Diagnose the Daiku CLI installation and integrations

Usage: `daiku doctor`

## `daiku email-sources create`

Create authorized senders for email imports.

Usage: `daiku email-sources create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku email-sources delete`

Delete authorized senders for email imports.

Usage: `daiku email-sources delete`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku email-sources list`

List authorized senders for email imports.

Usage: `daiku email-sources list`

Flags:

- `--household` (string): household pk

## `daiku email-sources update`

Update authorized senders for email imports.

Usage: `daiku email-sources update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku events create`

Create a shared event as organizer.

Usage: `daiku events create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--yes` (bool): confirm the requested write

## `daiku events get`

Review participants, purchases, balances and settlement payments.

Usage: `daiku events get`

Flags:

- `--id` (string) (required): id

## `daiku events invitation`

Reveal the organizer invitation for an open event only on explicit request.

Usage: `daiku events invitation`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku events join`

Join a shared event as the authenticated user with action join.

Usage: `daiku events join`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku events list`

List shared events in which you participate.

Usage: `daiku events list`

## `daiku events update`

Save or delete a purchase, manage participants, extend or close an event, confirm or undo a received payment. Use the current version when editing.

Usage: `daiku events update`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku exchange-rates`

List server-resolved exchange rates

Usage: `daiku exchange-rates`

Flags:

- `--date` (string): requested date (YYYY-MM-DD; server resolves prior business day)
- `--history-days` (int): daily history (1–90 days)

## `daiku exposure-watches create`

Create exposure watches.

Usage: `daiku exposure-watches create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--yes` (bool): confirm the requested write

## `daiku exposure-watches delete`

Delete exposure watches.

Usage: `daiku exposure-watches delete`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku exposure-watches get`

Get exposure watches.

Usage: `daiku exposure-watches get`

Flags:

- `--id` (string) (required): id

## `daiku exposure-watches list`

List exposure watches.

Usage: `daiku exposure-watches list`

Flags:

- `--ordering` (string): ordering
- `--page` (int): page
- `--search` (string): search

## `daiku exposure-watches update`

Update exposure watches.

Usage: `daiku exposure-watches update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku guidance get`

Read onboarding milestones for this household.

Usage: `daiku guidance get`

Flags:

- `--household` (string): household pk

## `daiku guidance update`

Update the current user’s onboarding checklist.

Usage: `daiku guidance update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku help`

Help about any command

Usage: `daiku help [command]`

## `daiku households archive`

Archive the selected household while keeping its history.

Usage: `daiku households archive`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku households clear`

Clear the household selected for the active profile

Usage: `daiku households clear`

## `daiku households create`

Create a household

Usage: `daiku households create`

Flags:

- `--default-accounts-by-currency` (string): JSON mapping of currencies to accounts
- `--display-currency` (string): display currency
- `--emoji` (string): household emoji
- `--first-accountable-date` (string): starting date YYYY-MM-DD
- `--name` (string) (required): household name
- `--use-builtin-category-rules` (bool): enable built-in rules

## `daiku households current`

Show the household selected for the active profile

Usage: `daiku households current`

## `daiku households delete`

Delete a household

Usage: `daiku households delete <household>`

Flags:

- `--yes` (bool): skip the interactive confirmation

## `daiku households get`

Get a household

Usage: `daiku households get <household>`

## `daiku households list`

List households

Usage: `daiku households list`

Flags:

- `--archived` (string): true for archived, all for both

## `daiku households mode`

Set household mode

Usage: `daiku households mode <household>`

Flags:

- `--uses-accounts` (bool) (required): account mode (required)

## `daiku households reorder`

Reorder households

Usage: `daiku households reorder`

Flags:

- `--id` (stringSlice): household IDs in desired order

## `daiku households unarchive`

Unarchive the selected household while keeping its history.

Usage: `daiku households unarchive`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku households update`

Update a household

Usage: `daiku households update <household>`

Flags:

- `--default-accounts-by-currency` (string): JSON mapping of currencies to accounts
- `--display-currency` (string): display currency
- `--emoji` (string): household emoji
- `--first-accountable-date` (string): starting date YYYY-MM-DD
- `--name` (string): household name
- `--use-builtin-category-rules` (bool): enable built-in rules

## `daiku households use`

Select the household for the active profile

Usage: `daiku households use <household>`

## `daiku imports commit`

Import a reviewed file or draft. Supply mappings as JSON strings. This creates transactions.

Usage: `daiku imports commit`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku imports detect`

Detect candidate import formats for a base64 file.

Usage: `daiku imports detect`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku imports draft`

Review a prepared import draft.

Usage: `daiku imports draft`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id

## `daiku imports preview`

Preview the selected import format. AI fallback can spend household credits.

Usage: `daiku imports preview`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku imports receipt`

Parse a receipt for review using household credits.

Usage: `daiku imports receipt`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku imports transcribe`

Transcribe an audio file using household credits.

Usage: `daiku imports transcribe`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku imports zcuentas-commit`

Import a reviewed Zcuentas export with JSON mapping strings.

Usage: `daiku imports zcuentas-commit`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku imports zcuentas-preview`

Preview the accounts and categories of a Zcuentas export.

Usage: `daiku imports zcuentas-preview`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku installments cancel-cuota`

Cancel one installment, future installments or the plan. Check scope first.

Usage: `daiku installments cancel-cuota`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--number` (int) (required): number
- `--scope` (string): scope
- `--yes` (bool): confirm the requested write

## `daiku installments create`

Create an installment plan

Usage: `daiku installments create`

Flags:

- `--account` (string): account ID
- `--account-amount` (string): amount posted to the selected account
- `--amount` (string) (required): purchase total as decimal string
- `--category` (string): category ID
- `--count` (int) (required): number of installments
- `--currency` (string) (required): currency code published by the installment API contract
- `--date` (string) (required): purchase date
- `--description` (string) (required): description
- `--household` (string): household ID (defaults to the selected household)
- `--tag-ids` (stringSlice): tag ID (repeatable)

## `daiku installments edit-cuota`

Change a scheduled installment using its plan and installment number.

Usage: `daiku installments edit-cuota`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--number` (int) (required): number
- `--yes` (bool): confirm the requested write

## `daiku installments get`

Show an installment plan

Usage: `daiku installments get ID`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku installments list`

List installment plans

Usage: `daiku installments list`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku installments pending`

Find plans with pending installments by account or search text.

Usage: `daiku installments pending`

Flags:

- `--account` (string): account
- `--household` (string): household pk
- `--page` (int): page
- `--page-size` (int): page size
- `--q` (string): q

## `daiku installments update`

Update an installment plan

Usage: `daiku installments update ID`

Flags:

- `--account` (string): account ID
- `--amount` (string): purchase total, never cuota amount
- `--category` (string): category ID
- `--clear-account` (bool): set account to null
- `--clear-category` (bool): set category to null
- `--currency` (string): currency code published by the installment API contract
- `--description` (string): description
- `--household` (string): household ID (defaults to the selected household)

## `daiku institutions create`

Create institution

Usage: `daiku institutions create`

Flags:

- `--country` (string): ISO country code
- `--domain` (string): domain
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string) (required): name

## `daiku institutions delete`

Delete institution

Usage: `daiku institutions delete <resource>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku institutions list`

List institutions

Usage: `daiku institutions list`

Flags:

- `--country` (string): country code
- `--household` (string): household ID (defaults to the selected household)

## `daiku institutions update`

Update institution

Usage: `daiku institutions update <resource>`

Flags:

- `--country` (string): ISO country code
- `--domain` (string): domain
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string): name

## `daiku mailbox create`

Enable a household import mailbox.

Usage: `daiku mailbox create`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku mailbox get`

Read household import mailbox settings.

Usage: `daiku mailbox get`

Flags:

- `--household` (string): household pk

## `daiku mailbox rotate`

Replace the household forwarding address. The previous address stops working.

Usage: `daiku mailbox rotate`

Flags:

- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku mailbox update`

Update email import preferences.

Usage: `daiku mailbox update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku mcp`

Run the Daiku MCP server over stdio

Usage: `daiku mcp`

Flags:

- `--allow-write` (bool): allow confirmed write tools

## `daiku members accept`

Accept a household invitation addressed to your authenticated email.

Usage: `daiku members accept`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--yes` (bool): confirm the requested write

## `daiku members delete`

Delete household members and roles.

Usage: `daiku members delete`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku members invite`

Send an email invitation to join this household with the specified role.

Usage: `daiku members invite`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku members list`

List household members and roles.

Usage: `daiku members list`

Flags:

- `--household` (string): household pk
- `--include-suspended` (bool): include suspended

## `daiku members update`

Update household members and roles.

Usage: `daiku members update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku pages create`

Create public account pages.

Usage: `daiku pages create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--yes` (bool): confirm the requested write

## `daiku pages delete`

Delete public account pages.

Usage: `daiku pages delete`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku pages eligible`

List accounts eligible for public pages.

Usage: `daiku pages eligible`

## `daiku pages get`

Get public account pages.

Usage: `daiku pages get`

Flags:

- `--id` (string) (required): id

## `daiku pages list`

List public account pages.

Usage: `daiku pages list`

## `daiku pages update`

Update public account pages.

Usage: `daiku pages update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku portfolios archive`

Archive the selected portfolio while keeping its history.

Usage: `daiku portfolios archive`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku portfolios buckets create`

Create a bucket

Usage: `daiku portfolios buckets create`

Flags:

- `--emoji` (string): bucket emoji
- `--name` (string) (required): bucket name
- `--portfolio` (string) (required): portfolio ID
- `--sort-order` (int): sort order
- `--type` (string) (required): bucket type: cash, investments, crypto, real_estate, vehicles, other

## `daiku portfolios buckets delete`

Delete a bucket

Usage: `daiku portfolios buckets delete <id>`

Flags:

- `--portfolio` (string) (required): portfolio ID
- `--yes` (bool): skip the interactive confirmation

## `daiku portfolios buckets list`

List buckets

Usage: `daiku portfolios buckets list`

Flags:

- `--portfolio` (string) (required): portfolio ID

## `daiku portfolios buckets update`

Update a bucket

Usage: `daiku portfolios buckets update <id>`

Flags:

- `--emoji` (string): bucket emoji
- `--name` (string): bucket name
- `--portfolio` (string) (required): portfolio ID
- `--sort-order` (int): sort order
- `--type` (string): bucket type: cash, investments, crypto, real_estate, vehicles, other

## `daiku portfolios create`

Create a portfolio

Usage: `daiku portfolios create`

Flags:

- `--default` (bool): make this the default portfolio
- `--display-currency` (string): ISO currency supported by Daiku
- `--emoji` (string): portfolio emoji
- `--name` (string) (required): portfolio name

## `daiku portfolios delete`

Delete a portfolio

Usage: `daiku portfolios delete <id>`

Flags:

- `--yes` (bool): skip the interactive confirmation

## `daiku portfolios get`

Get a portfolio

Usage: `daiku portfolios get <id>`

## `daiku portfolios holdings`

Show server-calculated portfolio holdings

Usage: `daiku portfolios holdings <id>`

## `daiku portfolios list`

List portfolios

Usage: `daiku portfolios list`

Flags:

- `--archived` (string): true for archived, all for both

## `daiku portfolios totals`

Show server-calculated assets, liabilities and net worth

Usage: `daiku portfolios totals <id>`

Flags:

- `--display-currency` (string): display currency

## `daiku portfolios unarchive`

Unarchive the selected portfolio while keeping its history.

Usage: `daiku portfolios unarchive`

Flags:

- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku portfolios update`

Update a portfolio

Usage: `daiku portfolios update <id>`

Flags:

- `--default` (bool): make this the default portfolio
- `--display-currency` (string): ISO currency supported by Daiku
- `--emoji` (string): portfolio emoji
- `--name` (string): portfolio name

## `daiku prices crypto-bulk`

Read market data for crypto bulk.

Usage: `daiku prices crypto-bulk`

Flags:

- `--symbols` (string) (required): symbols

## `daiku prices crypto-quote`

Read market data for crypto quote.

Usage: `daiku prices crypto-quote`

Flags:

- `--symbol` (string) (required): symbol

## `daiku prices crypto-search`

Read market data for crypto search.

Usage: `daiku prices crypto-search`

Flags:

- `--q` (string) (required): q

## `daiku prices history`

Read market data for history.

Usage: `daiku prices history`

Flags:

- `--from` (string): from
- `--symbol` (string) (required): symbol

## `daiku prices news`

Read market data for news.

Usage: `daiku prices news`

Flags:

- `--lang` (string): lang
- `--limit` (int): limit
- `--symbol` (string) (required): symbol

## `daiku prices quote`

Read market data for quote.

Usage: `daiku prices quote`

Flags:

- `--symbol` (string) (required): symbol

## `daiku prices search`

Read market data for search.

Usage: `daiku prices search`

Flags:

- `--q` (string) (required): q

## `daiku profile add`

Add a profile

Usage: `daiku profile add <name>`

Flags:

- `--api-url` (string): Daiku API URL

## `daiku profile list`

List profiles

Usage: `daiku profile list`

## `daiku profile remove`

Remove a profile and its local credentials

Usage: `daiku profile remove <name>`

Flags:

- `--yes` (bool): skip the interactive confirmation

## `daiku profile use`

Select the active profile

Usage: `daiku profile use <name>`

## `daiku projections`

Manage projection scenarios and rules

Usage: `daiku projections`

## `daiku projections calculate`

Calculate a projection on the server

Usage: `daiku projections calculate`

Flags:

- `--display-currency` (string): display currency
- `--portfolio` (string) (required): portfolio ID
- `--scenario` (string) (required): scenario ID

## `daiku projections retirement`

Calculate retirement readiness on the server

Usage: `daiku projections retirement`

Flags:

- `--display-currency` (string): display currency
- `--expected-return` (float64): expected-return assumption
- `--life-expectancy` (float64): life-expectancy assumption
- `--portfolio` (string) (required): portfolio ID
- `--scenario` (string) (required): scenario ID
- `--withdrawal-rate` (float64): withdrawal-rate assumption

## `daiku projections rule-types get`

Get a projection rule type

Usage: `daiku projections rule-types get <type>`

## `daiku projections rule-types list`

List available projection rule types

Usage: `daiku projections rule-types list`

## `daiku projections rules create`

Create a projection rule

Usage: `daiku projections rules create`

Flags:

- `--category` (string) (required): asset, debt, income or expense
- `--config` (string) (required): JSON object using config_fields from daiku projections rule-types get <type>
- `--display-order` (int): display order
- `--enabled` (bool): enable rule
- `--scenario` (string) (required): scenario ID
- `--type` (string) (required): server rule type; inspect with daiku projections rule-types list

## `daiku projections rules delete`

Delete a projection rule

Usage: `daiku projections rules delete <id>`

Flags:

- `--scenario` (string) (required): scenario ID
- `--yes` (bool): skip the interactive confirmation

## `daiku projections rules list`

List projection rules

Usage: `daiku projections rules list`

Flags:

- `--scenario` (string) (required): scenario ID

## `daiku projections rules update`

Update a projection rule

Usage: `daiku projections rules update <id>`

Flags:

- `--category` (string): asset, debt, income or expense
- `--config` (string): JSON object using config_fields from daiku projections rule-types get <type>
- `--display-order` (int): display order
- `--enabled` (bool): enable rule
- `--scenario` (string) (required): scenario ID
- `--type` (string): server rule type; inspect with daiku projections rule-types list

## `daiku projections scenarios create`

Create a projection scenario

Usage: `daiku projections scenarios create`

Flags:

- `--active` (bool): make scenario active
- `--birth-year` (int): birth year
- `--color` (string): display color
- `--display-order` (int): display order
- `--name` (string) (required): scenario name
- `--portfolio` (string) (required): portfolio ID

## `daiku projections scenarios delete`

Delete a projection scenario

Usage: `daiku projections scenarios delete <id>`

Flags:

- `--portfolio` (string) (required): portfolio ID
- `--yes` (bool): skip the interactive confirmation

## `daiku projections scenarios list`

List projection scenarios

Usage: `daiku projections scenarios list`

Flags:

- `--portfolio` (string) (required): portfolio ID

## `daiku projections scenarios update`

Update a projection scenario

Usage: `daiku projections scenarios update <id>`

Flags:

- `--active` (bool): make scenario active
- `--birth-year` (int): birth year
- `--clear-birth-year` (bool): clear the birth year
- `--color` (string): display color
- `--display-order` (int): display order
- `--name` (string): scenario name
- `--portfolio` (string) (required): portfolio ID

## `daiku recurring`

Manage recurring templates and their occurrences

Usage: `daiku recurring`

## `daiku recurring create`

Create a recurring template

Usage: `daiku recurring create`

Flags:

- `--account` (string): source account ID
- `--active` (bool): whether the template is active
- `--amount` (string) (required): amount
- `--category` (string): category ID
- `--creation-mode` (string) (required): creation mode: auto or confirm
- `--currency` (string) (required): ISO currency published by the API contract
- `--day` (int) (required): day of month (1-31)
- `--description` (string) (required): description
- `--destination-account` (string): destination account ID for transfers
- `--frequency` (string) (required): frequency: monthly or yearly
- `--household` (string): household ID (defaults to the selected household)
- `--month` (int): month of year for yearly templates (1-12)
- `--start-date` (string): start date (YYYY-MM-DD)
- `--type` (string) (required): transaction type: expense, income or transfer

## `daiku recurring delete`

Delete a recurring template

Usage: `daiku recurring delete <id>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku recurring generate`

Generate due recurring transactions for the household. Review the templates first.

Usage: `daiku recurring generate`

Flags:

- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku recurring list`

List recurring templates

Usage: `daiku recurring list`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku recurring occurrences confirm`

Confirm an occurrence as a human entry

Usage: `daiku recurring occurrences confirm <id>`

Flags:

- `--amount` (string) (required): final amount
- `--date` (string) (required): final date (YYYY-MM-DD)
- `--household` (string): household ID (defaults to the selected household)
- `--to-amount` (string): final destination amount for transfers
- `--yes` (bool): skip the interactive confirmation

## `daiku recurring occurrences list`

List recurring occurrences

Usage: `daiku recurring occurrences list`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--status` (string): occurrence status

## `daiku recurring occurrences skip`

Skip a pending occurrence

Usage: `daiku recurring occurrences skip <id>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku recurring occurrences snooze`

Snooze a pending occurrence

Usage: `daiku recurring occurrences snooze <id>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--until` (string) (required): reminder date (YYYY-MM-DD)

## `daiku recurring update`

Update a recurring template

Usage: `daiku recurring update <id>`

Flags:

- `--account` (string): source account ID
- `--active` (bool): whether the template is active
- `--amount` (string): amount
- `--category` (string): category ID
- `--clear-account` (bool): clear the source account
- `--clear-category` (bool): clear the category
- `--clear-destination-account` (bool): clear the destination account
- `--clear-month` (bool): clear the month of year
- `--creation-mode` (string): creation mode: auto or confirm
- `--currency` (string): ISO currency published by the API contract
- `--day` (int): day of month (1-31)
- `--description` (string): description
- `--destination-account` (string): destination account ID for transfers
- `--frequency` (string): frequency: monthly or yearly
- `--household` (string): household ID (defaults to the selected household)
- `--month` (int): month of year for yearly templates (1-12)
- `--start-date` (string): start date (YYYY-MM-DD)
- `--type` (string): transaction type: expense, income or transfer

## `daiku reports`

Inspect server-calculated portfolio reports

Usage: `daiku reports`

## `daiku reports annual`

Review annual transactions with optional scheduled estimates and creator split.

Usage: `daiku reports annual`

Flags:

- `--household` (string): household pk
- `--include-future` (int): include future
- `--split` (string): split
- `--tag` (stringSlice): tag
- `--year` (int): year

## `daiku reports breakdown`

Read net worth by component and period.

Usage: `daiku reports breakdown`

Flags:

- `--currency` (string): currency
- `--period` (string): period

## `daiku reports composition`

Read portfolio composition by group.

Usage: `daiku reports composition`

Flags:

- `--currency` (string): currency
- `--group-by` (string): group by
- `--portfolio` (string): portfolio

## `daiku reports currency-exposure`

Show server-calculated currency exposure

Usage: `daiku reports currency-exposure`

Flags:

- `--currency` (string): display currency (UYU, USD, EUR, BRL, GBP, ARS, UI, CLP, COP, MXN, PEN, PYG, BOB, VES, GTQ, HNL, CRC, NIO, PAB, DOP)
- `--date` (string): snapshot date (YYYY-MM-DD; server default today)
- `--portfolio` (string): portfolio ID (omit for user-wide aggregate)

## `daiku reports exposure`

Read exposure by asset.

Usage: `daiku reports exposure`

Flags:

- `--currency` (string): currency
- `--portfolio` (string): portfolio

## `daiku reports health`

Read portfolio health metrics.

Usage: `daiku reports health`

Flags:

- `--currency` (string): currency
- `--portfolio` (string): portfolio

## `daiku reports insights`

Generate a portfolio summary using personal AI credits.

Usage: `daiku reports insights`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--yes` (bool): confirm the requested write

## `daiku reports net-worth`

Show the server-calculated net worth series

Usage: `daiku reports net-worth`

Flags:

- `--currency` (string): display currency (UYU, USD, EUR, BRL, GBP, ARS, UI, CLP, COP, MXN, PEN, PYG, BOB, VES, GTQ, HNL, CRC, NIO, PAB, DOP)
- `--end` (string): final month (YYYY-MM; server default current month)
- `--months` (int): number of monthly snapshots (1-60; server default 12)
- `--portfolio` (string): portfolio ID (omit for user-wide aggregate)

## `daiku reports news`

Find news relevant to holdings.

Usage: `daiku reports news`

Flags:

- `--currency` (string): currency
- `--lang` (string): lang
- `--portfolio` (string): portfolio

## `daiku reports scope`

Read inclusion preferences for net worth.

Usage: `daiku reports scope`

## `daiku reports series`

Get a monthly series grouped by dimension.

Usage: `daiku reports series`

Flags:

- `--dimension` (string): dimension
- `--end` (string): end
- `--household` (string): household pk
- `--months` (int): months
- `--tag` (stringSlice): tag

## `daiku reports set-scope`

Change inclusion in net worth.

Usage: `daiku reports set-scope`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--yes` (bool): confirm the requested write

## `daiku reports spending`

Read household totals, category breakdowns and comparisons.

Usage: `daiku reports spending`

Flags:

- `--date-from` (string): date from
- `--date-to` (string): date to
- `--household` (string): household pk
- `--month` (string): month
- `--rollup` (string): rollup
- `--year` (int): year

## `daiku reports trend`

Compare selected months as comma-separated YYYY-MM values.

Usage: `daiku reports trend`

Flags:

- `--household` (string): household pk
- `--months` (string): months

## `daiku samples clear`

Remove only sample transactions and accounts.

Usage: `daiku samples clear`

Flags:

- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku samples create`

Add example transactions.

Usage: `daiku samples create`

Flags:

- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku samples status`

Check for sample data.

Usage: `daiku samples status`

Flags:

- `--household` (string): household pk

## `daiku saved-views create`

Create saved views.

Usage: `daiku saved-views create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku saved-views delete`

Delete saved views.

Usage: `daiku saved-views delete`

Flags:

- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku saved-views list`

List saved views.

Usage: `daiku saved-views list`

Flags:

- `--household` (string): household pk

## `daiku saved-views update`

Update saved views.

Usage: `daiku saved-views update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku shares create`

Create portfolio sharing permissions.

Usage: `daiku shares create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--portfolio` (string) (required): portfolio pk
- `--yes` (bool): confirm the requested write

## `daiku shares delete`

Delete portfolio sharing permissions.

Usage: `daiku shares delete`

Flags:

- `--id` (string) (required): id
- `--portfolio` (string) (required): portfolio pk
- `--yes` (bool): confirm the requested write

## `daiku shares list`

List portfolio sharing permissions.

Usage: `daiku shares list`

Flags:

- `--portfolio` (string) (required): portfolio pk

## `daiku tags create`

Create tag

Usage: `daiku tags create`

Flags:

- `--color` (string): color
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string) (required): name

## `daiku tags delete`

Delete tag

Usage: `daiku tags delete <resource>`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku tags list`

List tags

Usage: `daiku tags list`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku tags update`

Update tag

Usage: `daiku tags update <resource>`

Flags:

- `--color` (string): color
- `--household` (string): household ID (defaults to the selected household)
- `--name` (string): name

## `daiku transactions assign`

Assign every unassigned income and expense to an account.

Usage: `daiku transactions assign`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku transactions bulk-create`

Create transactions in bulk

Usage: `daiku transactions bulk-create`

Flags:

- `--file` (string) (required): JSON file, or - for stdin
- `--household` (string): household ID (defaults to the selected household)

## `daiku transactions bulk-update`

Update matching transactions in bulk

Usage: `daiku transactions bulk-update`

Flags:

- `--file` (string) (required): JSON file, or - for stdin
- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku transactions create`

Create a transaction

Usage: `daiku transactions create`

Flags:

- `--account` (string): account ID
- `--account-amount` (string): amount posted to the selected account
- `--amount` (string) (required): decimal amount
- `--category` (string): category ID
- `--currency` (string): currency code published by the transaction API contract
- `--date` (string): transaction date (YYYY-MM-DD)
- `--description` (string) (required): description
- `--household` (string): household ID (defaults to the selected household)
- `--recurring` (string): recurring expense ID
- `--tag` (stringSlice): tag ID (repeatable)
- `--type` (string): expense or income

## `daiku transactions delete`

Delete a transaction

Usage: `daiku transactions delete ID`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--scope` (string): this, future, or plan for installments
- `--yes` (bool): skip the interactive confirmation

## `daiku transactions delete-all`

Delete the exact set returned by transactions preview-delete

Usage: `daiku transactions delete-all`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--selection` (string): fingerprint returned by transactions preview-delete
- `--yes` (bool): confirm the previewed deletion

## `daiku transactions delete-selected`

Delete 1–200 selected transaction IDs and their transfer peers.

Usage: `daiku transactions delete-selected`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku transactions descriptions`

Suggest descriptions from household history.

Usage: `daiku transactions descriptions`

Flags:

- `--household` (string): household pk
- `--q` (string): q
- `--type` (string): type

## `daiku transactions get`

Get a transaction

Usage: `daiku transactions get ID`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku transactions list`

List transactions

Usage: `daiku transactions list`

Flags:

- `--account` (string): account ID
- `--all` (bool): fetch every matching transaction without pagination
- `--category` (string): category ID
- `--credit-card` (string): credit card ID
- `--currency` (string): transaction currency code
- `--from` (string): inclusive start date
- `--household` (string): household ID (defaults to the selected household)
- `--kind` (string): recurring or one-time
- `--month` (int): month 1-12
- `--ordering` (string): newest, oldest, amount_high, or amount_low
- `--page` (int): page number (starts at 1)
- `--page-size` (int): results per page (1-200)
- `--query` (string): search query
- `--tag` (stringSlice): tag ID (repeatable)
- `--to` (string): inclusive end date
- `--type` (string): expense, income, or transfer (omit to include adjustments)
- `--year` (int): four-digit year

## `daiku transactions move`

Move a transaction between households. Run dry_run first.

Usage: `daiku transactions move`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--id` (string) (required): id
- `--yes` (bool): confirm the requested write

## `daiku transactions parse-text`

Interpret a transcript using household AI credits for review.

Usage: `daiku transactions parse-text`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku transactions preview-delete`

Preview all transactions to delete and return their selection fingerprint

Usage: `daiku transactions preview-delete`

Flags:

- `--household` (string): household ID (defaults to the selected household)

## `daiku transactions search`

Search transactions

Usage: `daiku transactions search`

Flags:

- `--account` (string): account ID
- `--all` (bool): fetch every matching transaction without pagination
- `--category` (string): category ID
- `--credit-card` (string): credit card ID
- `--currency` (string): transaction currency code
- `--from` (string): inclusive start date
- `--household` (string): household ID (defaults to the selected household)
- `--kind` (string): recurring or one-time
- `--month` (int): month 1-12
- `--ordering` (string): newest, oldest, amount_high, or amount_low
- `--page` (int): page number (starts at 1)
- `--page-size` (int): results per page (1-200)
- `--query` (string): search query
- `--tag` (stringSlice): tag ID (repeatable)
- `--to` (string): inclusive end date
- `--type` (string): expense, income, or transfer (omit to include adjustments)
- `--year` (int): four-digit year

## `daiku transactions suggest-category`

Suggest a category. Optional AI uses household credits.

Usage: `daiku transactions suggest-category`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku transactions suggest-concept`

Suggest a rule concept using household AI credits.

Usage: `daiku transactions suggest-concept`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--household` (string): household pk
- `--yes` (bool): confirm the requested write

## `daiku transactions unassigned`

Count unassigned transactions.

Usage: `daiku transactions unassigned`

Flags:

- `--household` (string): household pk

## `daiku transactions update`

Update a transaction

Usage: `daiku transactions update ID`

Flags:

- `--account` (string): account ID
- `--account-amount` (string): amount posted to the selected account
- `--amount` (string): decimal amount
- `--category` (string): category ID
- `--clear-account` (bool): set account to null
- `--clear-account-amount` (bool): set account_amount to null
- `--clear-category` (bool): set category to null
- `--clear-recurring` (bool): set recurring_expense to null
- `--clear-tags` (bool): replace tag_ids with an empty list
- `--currency` (string): currency code published by the transaction API contract
- `--date` (string): transaction date (YYYY-MM-DD)
- `--description` (string): description
- `--household` (string): household ID (defaults to the selected household)
- `--recurring` (string): recurring expense ID
- `--tag` (stringSlice): tag ID (repeatable)
- `--type` (string): expense, income, transfer, or adjustment

## `daiku transfers candidates`

List transfer candidates

Usage: `daiku transfers candidates TRANSACTION_ID`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--window-days` (int): days around the transaction

## `daiku transfers convert`

Convert a transaction to a transfer

Usage: `daiku transfers convert TRANSACTION_ID`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--peer` (string): existing peer transaction ID
- `--peer-amount` (string): peer decimal amount
- `--to-account` (string): destination account ID
- `--yes` (bool): skip the interactive confirmation

## `daiku transfers create`

Create a balanced transfer

Usage: `daiku transfers create`

Flags:

- `--amount` (string) (required): source decimal amount
- `--date` (string): transfer date
- `--description` (string): description
- `--from-account` (string) (required): source account ID
- `--household` (string): household ID (defaults to the selected household)
- `--to-account` (string) (required): destination account ID
- `--to-amount` (string): destination decimal amount

## `daiku transfers unlink`

Unlink both transfer legs

Usage: `daiku transfers unlink TRANSACTION_ID`

Flags:

- `--household` (string): household ID (defaults to the selected household)
- `--yes` (bool): skip the interactive confirmation

## `daiku usage ai`

Read your AI usage.

Usage: `daiku usage ai`

## `daiku usage limits`

Read resource limits for yourself, a household or a portfolio.

Usage: `daiku usage limits`

Flags:

- `--household-id` (string): household id
- `--portfolio-id` (string): portfolio id

## `daiku version`

Print the Daiku CLI version

Usage: `daiku version`

## `daiku wallet create`

Create a public-address wallet connection. Never supply private keys or seed phrases.

Usage: `daiku wallet create`

Flags:

- `--body` (string) (required): JSON request matching the operation schema
- `--portfolio` (string) (required): portfolio pk
- `--yes` (bool): confirm the requested write

## `daiku wallet delete`

Delete a public-address wallet connection. Never supply private keys or seed phrases.

Usage: `daiku wallet delete`

Flags:

- `--portfolio` (string) (required): portfolio pk
- `--yes` (bool): confirm the requested write

## `daiku wallet get`

Get a public-address wallet connection. Never supply private keys or seed phrases.

Usage: `daiku wallet get`

Flags:

- `--portfolio` (string) (required): portfolio pk

## `daiku wallet update`

Update a public-address wallet connection. Never supply private keys or seed phrases.

Usage: `daiku wallet update`

Flags:

- `--body` (string): JSON request matching the operation schema
- `--portfolio` (string) (required): portfolio pk
- `--yes` (bool): confirm the requested write
