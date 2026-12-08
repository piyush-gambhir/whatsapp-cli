# Authentication and configuration

The CLI has no login, no profiles and no config file. Every setting comes from the environment, and
nothing secret is ever written to disk.

## Settings

| Variable | Required | Meaning |
| --- | --- | --- |
| `WHATSAPP_ACCESS_TOKEN` | for API commands | Meta system user access token with `whatsapp_business_management` |
| `WHATSAPP_BUSINESS_ACCOUNT_ID` | for `account`, `numbers list`, `templates`, `analytics` | Numeric WhatsApp Business Account (WABA) id |
| `WHATSAPP_API_VERSION` | no | Graph API version, default `v25.0`, at least `v24.0` |
| `WHATSAPP_GRAPH_URL` | no | Graph API base URL override, for tests only |
| `WHATSAPP_NO_BUG_REPORTS` / `NO_BUG_REPORTS` | no | Turn off `report-bug` and the recording of failed commands |
| `XDG_CONFIG_HOME` | no | Moves the report-bug state directory (see below) |

There is a single auth method: a bearer access token. There is no precedence to resolve: if
`WHATSAPP_ACCESS_TOKEN` is unset, API commands fail with a message saying so, before any request.
`numbers get <id>` needs only the token; the other API commands also need the account id, which
must be numeric.

## Getting a token

Use a system user token rather than a short-lived user token:

1. In Meta Business Suite, open Business settings > Users > System users and create (or pick) a
   system user.
2. Assign it the WhatsApp Business Account as an asset.
3. Generate a token for your app with the `whatsapp_business_management` permission. Read-only use
   needs nothing more; do not grant `whatsapp_business_messaging` for this CLI.
4. Find the WABA id in WhatsApp Manager (account settings) or Business settings > Accounts >
   WhatsApp accounts.

```bash
export WHATSAPP_ACCESS_TOKEN=...            # keep it in a secret manager or CI secret
export WHATSAPP_BUSINESS_ACCOUNT_ID=1029...
whatsapp account get                        # proves the token and account id work
```

To revoke a token, regenerate or remove it for the system user in Business settings.

## How the token is handled

- Sent only in an `Authorization: Bearer` header, never in a URL.
- `paging.next` and `paging.previous` URLs in Graph responses can carry a token, so they are removed
  from output. Page with `--after`.
- Kept out of error messages and output, and never written to disk.
- Every request is a `GET`; the token cannot be used by this CLI to send messages or change anything.

## Local files

The CLI stores no credentials and no settings. The only files it writes are for `report-bug`, in
`~/.config/whatsapp-cli/` (or `$XDG_CONFIG_HOME/whatsapp-cli/`), directory mode `0700`:

| File | Contents | Mode |
| --- | --- | --- |
| `last-failure.json` | The last failed command, with every value masked and the error scrubbed | `0600` |
| `reports.json` | Timestamps of filed reports, for the 5-a-day limit | `0600` |
