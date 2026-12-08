# Security policy

Security fixes target the latest release. Update before reporting a potential issue.

Please report vulnerabilities privately using [GitHub private vulnerability reporting](https://github.com/piyush-gambhir/whatsapp-cli/security/advisories/new). Do not include real access tokens, phone numbers, message content, or other private data in a public issue.

This CLI stores no credentials or settings locally. The access token is read from `WHATSAPP_ACCESS_TOKEN`, sent only in an `Authorization` header (never in a URL), and kept out of error messages and output. The `paging.next` and `paging.previous` URLs in Graph responses can carry a token, so they are removed from output.

Every operation is a read: each request is a `GET` to the WhatsApp Business Management API on the Graph API. The CLI cannot send messages or change templates, numbers, or the account. Use a system user token with only the permissions you need (`whatsapp_business_management`).

The CLI makes no background requests and has no update check. GitHub is contacted only by `install.sh` and by `whatsapp report-bug`, which files a public issue on this repository (through `gh`, or by printing a prefilled link). Before anything leaves the machine, the failed command is reduced to command words and flag names, and tokens, emails, URLs, hostnames, IPs, numbers of 6 or more digits (phone numbers, account and phone number ids), short ids, names, bracketed and quoted text, and the values typed on the failed command are removed; Graph trace ids are dropped. `NO_BUG_REPORTS=1` or `WHATSAPP_NO_BUG_REPORTS=1` turns reporting off entirely. The scrubbed last failure and the report rate limit are the only files the CLI writes, in `~/.config/whatsapp-cli/` (mode 0600). Use `--dry-run` to see exactly what would be filed. Release checksums detect corruption or mismatched downloads; they are not a separate publisher signature.

Meta controls the Graph API. Report WhatsApp platform vulnerabilities through Meta's security reporting process rather than this repository.
