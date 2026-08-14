# spoti

A Spotify CLI, backed by the official Spotify Web API instead of cookie
scraping. Command layout follows [spogo](https://spogo.sh/commands.html);
API coverage follows [spotifyify](https://github.com/mathisarends/spotifyify).

## Setup

1. Create an app at the [Spotify Developer Dashboard](https://developer.spotify.com/dashboard).
2. Add a redirect URI to the app, e.g. `http://127.0.0.1:8888/callback`.
3. Register the credentials with spoti:

   ```sh
   spoti auth setup --client-id <id> --redirect-uri http://127.0.0.1:8888/callback
   ```

   A client secret is optional — spoti uses the Authorization Code flow with
   PKCE, which works for public (secret-less) apps too. Pass `--client-secret`
   if your app is confidential.

   Credentials can also come from env vars instead of `auth setup`:
   `SPOTI_CLIENT_ID`, `SPOTI_CLIENT_SECRET`, `SPOTI_REDIRECT_URI`.

4. Log in:

   ```sh
   spoti auth login
   ```

   This opens the Spotify consent page in your browser and captures the
   redirect on a local server. Tokens are cached in your user config
   directory (`~/.config/spoti` on Linux/macOS, `%AppData%\spoti` on
   Windows) and refreshed automatically.

## Commands

| Group      | Commands                                                              |
| ---------- | ---------------------------------------------------------------------- |
| `auth`     | `setup`, `login`, `status`, `logout`                                   |
| `search`   | `search <track\|album\|artist\|playlist\|show\|episode> <query>`       |
| `info`     | `info <track\|album\|artist\|playlist\|show\|episode> <id>`            |
| playback   | `play`, `pause`, `next`, `prev`, `seek`, `volume`, `shuffle`, `repeat`, `status` |
| `queue`    | `show`, `add`                                                          |
| `library`  | `list`, `save`, `remove`                                               |
| `playlist` | `list`, `tracks`, `create`, `add`, `remove`, `replace`, `delete`       |
| `user`     | `me`, `top-tracks`, `top-artists`, `history`                           |
| `device`   | `list`, `transfer`                                                     |

Run `spoti <command> --help` for flags on any command.

### Agent-friendly usage

All read commands support `--json`. List commands return Spotify paging objects
where the API provides them, including `items`, `total`, `limit`, and `offset`.
Use `--limit 1..50` and `--offset N` to page through search results, playlists,
library items, and top items.

```sh
spoti search track "bohemian rhapsody" --limit 5 --json
spoti playlist tracks spotify:playlist:<id> --offset 50 --json
spoti status --json
```

Commands that accept Spotify items understand all of these forms and normalize
them to the type required by the command:

```text
2JiDi0qAXsPwhPqA2qaKGt
spotify:track:2JiDi0qAXsPwhPqA2qaKGt
https://open.spotify.com/track/2JiDi0qAXsPwhPqA2qaKGt?si=...
```

Human-readable list output includes canonical Spotify URIs, so it can be passed
directly to `library save/remove`, `playlist add/remove`, `queue add`, `play`, or
`info`. Empty human-readable results print `No results.` to stderr while keeping
exit status 0. Invalid item types, limits, offsets, and numeric values fail before
an API request is made.

`playlist replace` requires at least one item to prevent accidental clearing.
`playlist delete` requires the explicit `--yes` confirmation flag. Repeated
resume (`play` without an item) and `pause` calls are successful no-ops when the
requested state already holds. For a bare playback context ID, disambiguate with
`play <id> --type album` (or `track`, `episode`, `artist`, `playlist`, or `show`).

## Build

```sh
go build -o spoti .
```

Run the automated checks with:

```sh
go test ./...
go vet ./...
```
