# spoti

A Spotify CLI, backed by the official Spotify Web API instead of cookie
scraping. Command layout follows [spogo](https://spogo.sh/commands.html);
API coverage follows [spotifyify](https://github.com/mathisarends/spotifyify).

## Install

Download the archive for your OS/arch from the
[latest release](https://github.com/mathisarends/spoti/releases/latest),
extract it, and put `spoti` (or `spoti.exe`) on your `PATH`.

Or build from source:

```sh
go install github.com/mathisarends/spoti@latest
```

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

| Group      | Commands                                                                         |
| ---------- | -------------------------------------------------------------------------------- |
| `auth`     | `setup`, `login`, `status`, `logout`                                             |
| `search`   | `search <track\|album\|artist\|playlist\|show\|episode> <query>`                 |
| `info`     | `info <track\|album\|artist\|playlist\|show\|episode> <id>`                      |
| playback   | `play`, `pause`, `next`, `prev`, `seek`, `volume`, `shuffle`, `repeat`, `status` |
| `queue`    | `show`, `add`                                                                    |
| `library`  | `list`, `save`, `remove`                                                         |
| `playlist` | `list`, `tracks`, `create`, `add`, `remove`, `replace`, `delete`                 |
| `user`     | `me`, `top-tracks`, `top-artists`, `history`                                     |
| `device`   | `list`, `transfer`                                                               |

Run `spoti <command> --help` for flags on any command. The playback commands
(`play`, `pause`, `next`, `prev`, `seek`, `volume`, `shuffle`, `repeat`,
`status`) are top-level — there is no `spoti playback` parent command.

The global `--json` flag is available on every command.

### `auth` — authentication

| Command       | Args | Flags                                              | Notes                                                                                                                    |
| ------------- | ---- | -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| `auth setup`  | —    | `--client-id`, `--client-secret`, `--redirect-uri` | Persists app credentials to the config dir; `--client-id` is required unless already saved or set via `SPOTI_CLIENT_ID`. |
| `auth login`  | —    | —                                                  | Opens the OAuth consent screen and captures the redirect on a local server (3 min timeout).                              |
| `auth status` | —    | —                                                  | Prints login state and granted scopes; also validates the cached session against the API.                                |
| `auth logout` | —    | —                                                  | Clears cached tokens.                                                                                                    |

### `search` — search the catalog

```
spoti search <track|album|artist|playlist|show|episode> <query...> [--limit 1-50] [--offset N]
```

Multi-word queries don't need quoting — trailing args are joined with spaces.
Default `--limit` is 10.

### `info` — fetch a single item

```
spoti info <track|album|artist|playlist|show|episode> <id>
```

`<id>` accepts a bare ID, `spotify:<type>:<id>` URI, or an `open.spotify.com`
URL.

### Playback

| Command                        | Args           | Flags                                  | Notes                                                                                                                                                                                               |
| ------------------------------ | -------------- | -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `play`                         | `[uri]`        | `--type` (default `track`), `--device` | With no arg, resumes playback (no-op if already playing). A track/episode URI is queued directly; album/artist/playlist/show URIs start context playback. A bare ID needs `--type` to disambiguate. |
| `pause`                        | —              | `--device`                             | No-op if already paused.                                                                                                                                                                            |
| `next`                         | —              | `--device`                             | Skip to next track.                                                                                                                                                                                 |
| `prev`                         | —              | `--device`                             | Skip to previous track.                                                                                                                                                                             |
| `seek <ms>`                    | position in ms | `--device`                             | `<ms>` must be a non-negative integer.                                                                                                                                                              |
| `volume <0-100>`               | percent        | `--device`                             |                                                                                                                                                                                                     |
| `shuffle <on\|off>`            | —              | `--device`                             |                                                                                                                                                                                                     |
| `repeat <track\|context\|off>` | —              | `--device`                             |                                                                                                                                                                                                     |
| `status`                       | —              | —                                      | Shows current track, position, device, volume, shuffle, and repeat state.                                                                                                                           |

`--device` targets a device ID from `spoti device list`; omitted, it uses
whatever device Spotify considers active.

### `queue` — playback queue

| Command           | Args                          | Flags                        | Notes                                                     |
| ----------------- | ----------------------------- | ---------------------------- | --------------------------------------------------------- |
| `queue show`      | —                             | `--limit` (default 20, 1-50) | Shows the currently playing item plus the upcoming queue. |
| `queue add <uri>` | track/episode id, URI, or URL | `--device`                   |                                                           |

### `library` — saved items

| Command                                          | Args            | Flags                              | Notes |
| ------------------------------------------------ | --------------- | ---------------------------------- | ----- |
| `library list <tracks\|albums\|shows\|episodes>` | —               | `--limit` (default 20), `--offset` |       |
| `library save <tracks\|albums> <id...>`          | one or more ids | —                                  |       |
| `library remove <tracks\|albums> <id...>`        | one or more ids | —                                  |       |

### `playlist` — create and modify playlists

| Command                                   | Args                          | Flags                              | Notes                                                                            |
| ----------------------------------------- | ----------------------------- | ---------------------------------- | -------------------------------------------------------------------------------- |
| `playlist list`                           | —                             | `--limit` (default 20), `--offset` | Playlists you own or follow.                                                     |
| `playlist tracks <playlist-id>`           | —                             | `--limit` (default 50), `--offset` |                                                                                  |
| `playlist create <name>`                  | playlist name                 | `--public`, `--description`        | Private by default.                                                              |
| `playlist add <playlist-id> <uri...>`     | one or more track/episode ids | —                                  |                                                                                  |
| `playlist remove <playlist-id> <uri...>`  | one or more track/episode ids | —                                  | Removes all occurrences of each item; reports how many occurrences were removed. |
| `playlist replace <playlist-id> <uri...>` | one or more track/episode ids | —                                  | Requires at least one item, to prevent accidental clearing.                      |
| `playlist delete <playlist-id>`           | —                             | `--yes` (required)                 | Deletes an owned playlist or unfollows one you don't own. Fails without `--yes`. |

### `user` — your listening data

| Command            | Args | Flags                                                                                                                | Notes                                                                         |
| ------------------ | ---- | -------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `user me`          | —    | —                                                                                                                    | Your Spotify profile.                                                         |
| `user top-tracks`  | —    | `--time-range` (`short_term`\|`medium_term`\|`long_term`, default `medium_term`), `--limit` (default 20), `--offset` |                                                                               |
| `user top-artists` | —    | same as above                                                                                                        |                                                                               |
| `user history`     | —    | `--limit` (default 20, 1-50)                                                                                         | Recently played tracks; no offset (Spotify's API doesn't page this endpoint). |

### `device` — Spotify Connect devices

| Command                       | Args | Flags       | Notes                                                       |
| ----------------------------- | ---- | ----------- | ----------------------------------------------------------- |
| `device list`                 | —    | —           |                                                             |
| `device transfer <device-id>` | —    | `--no-play` | Transfers playback and starts it unless `--no-play` is set. |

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
