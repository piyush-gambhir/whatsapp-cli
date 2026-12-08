# WhatsApp CLI command reference

Generated from the command tree. Run `make docs` to refresh.

Global flags apply to every command.

```text
  -o, --output string   output format: json (default "json")
```

## whatsapp

Read a WhatsApp Business Account: numbers, templates and analytics

Read-only access to the WhatsApp Business Management API.

Settings: WHATSAPP_ACCESS_TOKEN (system user token),
WHATSAPP_BUSINESS_ACCOUNT_ID (the WABA), WHATSAPP_API_VERSION (default v25.0).

```text
whatsapp
```

## whatsapp account

The WhatsApp Business Account

```text
whatsapp account
```

## whatsapp account get

Name, currency, timezone, review status

```text
whatsapp account get
```

## whatsapp analytics

Messages and pricing for a time window

```text
whatsapp analytics
```

## whatsapp analytics messages

Messages sent and delivered

```text
whatsapp analytics messages [flags]
```

```text
      --country strings      limit to these 2-letter country codes (repeatable)
      --from string          start: YYYY-MM-DD (UTC) or a unix time (default 7 days ago)
      --granularity string   HALF_HOUR, or the day and month values this metric takes (default "DAY")
      --phone strings        limit to these phone numbers (repeatable)
      --to string            end: YYYY-MM-DD (UTC, exclusive) or a unix time (default now)
```

## whatsapp analytics pricing

Delivered messages and cost per pricing category (per-message pricing)

```text
whatsapp analytics pricing [flags]
```

```text
      --country strings      limit to these 2-letter country codes (repeatable)
      --dimension strings    break down by: COUNTRY,PHONE,PRICING_CATEGORY,PRICING_TYPE,TIER (repeatable)
      --from string          start: YYYY-MM-DD (UTC) or a unix time (default 7 days ago)
      --granularity string   HALF_HOUR, or the day and month values this metric takes (default "DAILY")
      --phone strings        limit to these phone numbers (repeatable)
      --to string            end: YYYY-MM-DD (UTC, exclusive) or a unix time (default now)
```

## whatsapp commands

Offline command discovery for agents

```text
whatsapp commands
```

## whatsapp commands resolve

Show the command, effect and flags that arguments would run, without running them

```text
whatsapp commands resolve -- <arguments>
```

```bash
  whatsapp commands resolve -- numbers list
```

## whatsapp numbers

Business phone numbers, quality ratings and limits

```text
whatsapp numbers
```

## whatsapp numbers get

One number by its id

```text
whatsapp numbers get <phone-number-id>
```

## whatsapp numbers list

Numbers in the account with quality rating and messaging limit (page with --after)

```text
whatsapp numbers list [flags]
```

```text
      --after string   paging.cursors.after from the previous page
```

## whatsapp report-bug

Report a bug in this CLI to its maintainers (scrubbed GitHub issue)

Report a bug in this CLI as a public GitHub issue on piyush-gambhir/whatsapp-cli.

Use it when the CLI itself misbehaves: a crash, wrong or missing output, a
confusing error, a flag that does not work, or a missing feature you needed.
Not for token or permission problems, typos, or Meta outages.

The last failed whatsapp command (if it failed in the last 15 minutes) is
attached automatically. Everything is scrubbed before it leaves your machine:
the command keeps only its words and flag names, and tokens, emails, URLs,
hosts, IPs, phone numbers, account and phone number ids, and quoted text are
removed from the error and from your title and description, as are the values
you typed if Meta echoes them back. The report includes the CLI version, OS
and auth method, never your account.

Reports are public. To turn reporting off, set NO_BUG_REPORTS=1 (every CLI by
this author) or WHATSAPP_NO_BUG_REPORTS=1 (this one): nothing is recorded and
report-bug refuses to file.

The CLI stays read-only for WhatsApp: this command writes to GitHub, not to
WhatsApp, needs no WhatsApp credentials, and sends nothing to Meta.

Filed with the GitHub CLI (gh) when it is installed and signed in; an open
report with the same title gets a comment instead of a duplicate. Without gh,
a prefilled link to open the issue is printed. At most 5 reports a day.

```text
whatsapp report-bug [flags]
```

```bash
  whatsapp report-bug -t "templates list ignores --category" -d "Ran templates list --category utility; got marketing templates"
  whatsapp report-bug -t "crash on analytics pricing" --dry-run
```

```text
  -d, --description string     what you ran, what you expected, what happened instead
      --dry-run[=true|false]   show the report without filing it
      --last[=true|false]      attach the last failed command even if it is older than 15 minutes
      --no-last[=true|false]   do not attach the last failed command
  -t, --title string           one line: what broke (required)
```

## whatsapp templates

Message templates and their review status

```text
whatsapp templates
```

## whatsapp templates list

Templates with status, category, language and quality

```text
whatsapp templates list [flags]
```

```text
      --after string      paging.cursors.after from the previous page
      --category string   MARKETING, UTILITY or AUTHENTICATION
      --limit int         most templates to return (1-500) (default 100)
      --name string       filter by template name (Graph's name filter)
      --status string     review status, e.g. APPROVED, PENDING, REJECTED, PAUSED, DISABLED, IN_APPEAL
```

## whatsapp version

Print build information

```text
whatsapp version
```
