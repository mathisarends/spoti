# spoti

Go CLI for Spotify, backed by the official Web API via OAuth PKCE (no cookie scraping).
Command taxonomy modeled after spogo (https://spogo.sh/commands.html); API surface modeled
after the mathisarends/spotifyify Python client.

## Code style

- No comments explaining what code does — names and structure should make that obvious.
- Only comment the non-obvious: a hidden constraint, why a workaround exists, a subtle invariant.
