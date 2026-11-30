# spoti

Go CLI for Spotify, backed by the official Web API via OAuth PKCE (no cookie scraping).
API surface modeled after the mathisarends/spotifyify Python client.

## Command contract

- Agent-first: `<namespace> <verb>`, no aliases. The rules in README.md apply to every command.
- Only `catalog search` takes free text. No implicit targets; the playing item needs `--current`.
- Validate all input before the first request that changes something.
- A new command needs an effect (`leaf`) and an entry in `cmd/contract_test.go`.

## Code style

- No comments explaining what code does — names and structure should make that obvious.
- Only comment the non-obvious: a hidden constraint, why a workaround exists, a subtle invariant.
