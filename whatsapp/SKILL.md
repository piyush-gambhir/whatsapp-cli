---
name: whatsapp
description: "Guide for reading a WhatsApp Business Account (WABA) from the terminal with the read-only `whatsapp` CLI. Use whenever the user asks about WhatsApp Business / WhatsApp Cloud API account details, business phone numbers, number quality rating (GREEN/YELLOW/RED), messaging limits or tiers, throughput, message templates (approved, pending, rejected, paused, why a template was rejected), template categories (marketing, utility, authentication), messages sent or delivered, or WhatsApp per-message pricing and cost by country or category. It cannot send messages or change anything."
---

# WhatsApp CLI: agent guide

The `whatsapp` binary reads a WhatsApp Business Account through Meta's Graph API. Output is always
JSON on stdout; errors go to stderr. Every request is a `GET`.

## Setup check

Settings come only from the environment (no login, no config file):

```bash
whatsapp account get        # proves WHATSAPP_ACCESS_TOKEN and WHATSAPP_BUSINESS_ACCOUNT_ID work
```

- `WHATSAPP_ACCESS_TOKEN`: system user token with `whatsapp_business_management`.
- `WHATSAPP_BUSINESS_ACCOUNT_ID`: the numeric WABA id.
- `WHATSAPP_API_VERSION`: optional, default `v25.0`, at least `v24.0`.

If they are missing, ask the user to export them (CI: repository secrets). Never invent, print or echo
the token, and never put it in a URL or a report.

## Safety

- Read-only by design: no command can send a message or change templates, numbers or the account.
  There is no `--yes` and no read-only flag because nothing writes to WhatsApp.
- `whatsapp commands resolve -- <args>` shows offline, without credentials, the command, `effect`
  (`read` for everything except `report-bug`) and flags the arguments would run.
- Inputs are checked before any request, so a usage error never reaches Meta.
- Graph rate limits surface as a Graph API error (exit 3) with Meta's code; wait before retrying.
  Nothing is retried automatically.

## IDs

- The account comes from `WHATSAPP_BUSINESS_ACCOUNT_ID`; commands take no account argument.
- `numbers get` takes the phone number **id** (from `numbers list`, field `id`), not the phone
  number. `--phone` filters in analytics take the phone number itself (`+91 98765 43210` is
  normalised to digits).
- Paging: pass `paging.cursors.after` from the previous page to `--after`.

## Core workflows

```bash
# account and numbers
whatsapp account get
whatsapp numbers list                              # quality_rating, status, messaging limit, throughput
whatsapp numbers list --after QVFI...              # next page
whatsapp numbers get 106540352242922

# templates
whatsapp templates list --status rejected          # rejected_reason says why
whatsapp templates list --status approved --category utility --limit 50
whatsapp templates list --name order_update

# analytics (window: last 7 days by default; --to is exclusive; within the last year)
whatsapp analytics messages --from 2026-10-01 --to 2026-10-08 --granularity DAY
whatsapp analytics messages --phone +14155550123 --country US
whatsapp analytics pricing --from 2026-10-01 --to 2026-10-08 \
  --dimension pricing_category --dimension country
whatsapp analytics pricing --granularity MONTHLY --from 2026-06-01
```

Granularity: `messages` takes `HALF_HOUR`, `DAY` or `MONTH`; `pricing` takes `HALF_HOUR`, `DAILY`
or `MONTHLY`. Pricing dimensions: `COUNTRY`, `PHONE`, `PRICING_CATEGORY`, `PRICING_TYPE`, `TIER`.
Values are case-insensitive. Empty results are real: do not invent numbers.

Not available: conversation analytics (conversation-based pricing ended 2025-07-01), template
analytics, messaging-limit history, and anything that sends or changes data.

## Output

The Graph response is printed as sent, except `paging.next` and `paging.previous` (they can carry the
token), which are removed. Large ids stay exact (no float rounding).

## When the CLI itself breaks

If a `whatsapp` command crashes, returns wrong or missing data, gives an error that doesn't say what
to do, or a feature you need is missing, report it right away (no need to ask):

```bash
whatsapp report-bug -t "<one line: what broke>" -d "<what you ran, expected, and got>"
```

The last failed command and its error are attached and scrubbed automatically (values you typed,
phone numbers, account and number ids, names, emails, hosts, tokens removed); it prints the issue URL as
JSON. It writes to GitHub, not WhatsApp, and needs no WhatsApp credentials, so it is allowed despite the
read-only design. `--dry-run` shows the report without filing. Reports are **public**: describe the
behavior, never the data. No business, template or people names, no phone numbers, no ids and no
message content in the title or description. Don't report token or permission problems (Graph code
190, 10, 200), your own invalid input, or Meta outages (HTTP 5xx). If it says bug reports are turned
off (`NO_BUG_REPORTS` or `WHATSAPP_NO_BUG_REPORTS`), don't report and don't work around it.

## Errors

Errors print `Error: <message>` to stderr. Exit codes: 1 usage or local error (fix the input), 2 a
crash (report it), 3 Graph API error with code, subcode and trace id (190 = invalid or expired token,
100 = bad parameter or id), 4 the API could not be reached.

Full reference: `docs/commands.md` (every command and flag), `docs/CREDENTIALS.md`, or
`whatsapp <command> --help`.
