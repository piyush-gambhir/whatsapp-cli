# WhatsApp CLI agent guide

Use `whatsapp --help` and `docs/commands.md` for current flags. See `whatsapp/SKILL.md` for operational guidance.

- Implementation: Go/Cobra in `cli-go/`; module `github.com/piyush-gambhir/whatsapp-cli/cli-go`.
- `make test`, `make vet`, `make build`, and `make docs` run from the repo root.
- Read-only by design: every request is a `GET` to the Graph API (the tests fail on any other method). Do not add send, template, or account-changing commands. `report-bug` is the one exception to "writes nothing": it files a GitHub issue, never touches WhatsApp, and needs no WhatsApp credentials.
- Settings come only from the environment: `WHATSAPP_ACCESS_TOKEN`, `WHATSAPP_BUSINESS_ACCOUNT_ID`, `WHATSAPP_API_VERSION` (default in `internal/graph`, at least v24.0), and `WHATSAPP_GRAPH_URL` (tests only). The token goes in a header, never in a URL, and `paging.next`/`paging.previous` are dropped from output because they can carry it.
- Tests use `httptest` servers and never contact Meta. Keep local input validation ahead of any request.
- There is no update notifier and no background request. Releases come from GitHub via `install.sh` and the release archives.
- Preserve stdout as command data and stderr as diagnostics. Exit codes: 0 ok, 1 usage or local error, 2 crash (panic), 3 Graph API error, 4 API unreachable.
- `commands resolve -- <args>` is the offline agent-cli/v1 resolver; every command resolves with effect `read`, except `report-bug`, which is conditional: `external-write` (GitHub), or `read` with `--dry-run`.
- Document user-visible changes and regenerate command docs (`make docs`) when flags change.
- Docs: when commands, flags or settings change, update `README.md`, `whatsapp/SKILL.md`, `docs/llms.txt` (every top-level command must appear), `docs/CREDENTIALS.md`, and run `make docs`.

## Bug reports from agents

`whatsapp report-bug` (`cli-go/cmd/report.go`, `cli-go/internal/report`) files scrubbed public GitHub issues labeled `agent-report` on `piyush-gambhir/whatsapp-cli`. `Execute` records every failed command (masked, with its typed values removed from the error via `MaskArgsValues` and `Config.Values`) and panic for it in `$XDG_CONFIG_HOME/whatsapp-cli` or `~/.config/whatsapp-cli`, the only files the CLI writes; Graph errors are recorded without their trace id. Allowed hosts are `graph.facebook.com` and `github.com`; phone numbers and WABA/phone number ids are removed as numbers of 6+ digits. `cmd/report_test.go` points `XDG_CONFIG_HOME` at a temp dir for the whole package and uses a fake `gh`. `NO_BUG_REPORTS` or `WHATSAPP_NO_BUG_REPORTS` turns all of it off (`report.Disabled`), including the crash hint. Reports are public, so scrubbing errs toward removing too much. `internal/report` is dependency-free and copied verbatim from the reference copy in linear-cli; never edit it here, change it there first and keep the copies in sync. Triage with `gh issue list -R piyush-gambhir/whatsapp-cli --label agent-report`.
