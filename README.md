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

   A local `.env` can supply those settings plus `SPOTI_DEVICE` and
   `SPOTI_CONFIG_DIR`. Exported variables take precedence. All auth commands
   use the selected profile, including status and logout.

4. Log in:

   ```sh
   spoti auth login
   ```

   This opens the Spotify consent page in your browser and captures the
   redirect on a local server. Tokens are cached in your user config
   directory (`~/.config/spoti` on Linux/macOS, `%AppData%\spoti` on
   Windows) and refreshed automatically.

## Quick start

```sh
spoti play bohemian rhapsody           # search and play the top track hit
spoti play daft punk -t artist --shuffle
spoti play -t playlist road trip       # your own playlist by name, else catalog
spoti pause                            # or: toggle, next/skip, prev/back
spoti volume -10                       # relative; also 40, +5, 80%
spoti seek 1:30                        # also +30s, -10s, 90000
spoti like                             # save the current track
spoti queue add mr brightside
spoti playlist add "Road Trip"         # add the current track
spoti device transfer kitchen          # device by (part of its) name
spoti status                           # aliases: now, np
```

## Referring to things

**Items** (tracks, albums, artists, playlists, shows, episodes) can be given as
any of these:

```text
spotify:track:2JiDi0qAXsPwhPqA2qaKGt
https://open.spotify.com/track/2JiDi0qAXsPwhPqA2qaKGt?si=...
2JiDi0qAXsPwhPqA2qaKGt                 # bare 22-character ID
bohemian rhapsody                      # search text (play, queue add, like, unlike, playlist add)
```

Search text needs no quoting; the top hit of the type given by `--type`
(default `track`) is used, and the confirmation names what was picked.

**Playlists** in `playlist ...` commands can also be referenced by the exact,
case-insensitive name of one of your playlists. Partial matches are suggested,
never used, since these commands modify playlists.

**Devices** (`--device`, `device transfer`) match by ID, exact name, or a unique
part of the name, case-insensitive. Set `SPOTI_DEVICE` to choose a default
device. When no device is active and exactly one is online, `play` starts
there instead of failing. Reading repeat or shuffle state and seeking relatively
require the selected device to be active. To play a podcast, pass an episode.

## Commands

Run `spoti <command> --help` for flags and examples. Playback commands are
top-level.

| Command                                              | Aliases                     | What it does                                                                     |
| ---------------------------------------------------- | --------------------------- | -------------------------------------------------------------------------------- |
| `play [item...\|search text]`                        | `resume`                    | Resume, or play an item or the top search hit. `-t/--type`, `--shuffle`.         |
| `pause`                                              |                             | Pause (no-op if already paused).                                                 |
| `toggle`                                             |                             | Play/pause.                                                                      |
| `next` / `prev`                                      | `skip` / `previous`, `back` | Skip forward or back.                                                            |
| `seek <position>`                                    |                             | `90000` ms, `1:30`, `1:02:03`, `90s`; `+`/`-` for relative.                      |
| `volume [0-100\|+N\|-N]`                             | `vol`                       | Show or set volume; relative changes are clamped to 0-100.                       |
| `shuffle [on\|off\|toggle]`                          |                             | Show or set shuffle.                                                             |
| `repeat [off\|track\|context]`                       |                             | Show or set repeat (`one` = track, `all` = context).                             |
| `status`                                             | `now`, `current`, `np`      | What is playing, where, and how.                                                 |
| `like` / `unlike [track...\|search text]`            | `save` / `unsave`           | Save or remove tracks; without args, the current track.                          |
| `queue show`                                         | `queue ls`                  | Current item and upcoming queue (`--limit`).                                     |
| `queue add <item...\|search text>`                   |                             | Append tracks or episodes to the queue.                                          |
| `search <type> <query...>`                           |                             | Search the catalog (`--limit`, `--offset`); supports `artist:`, `year:` filters. |
| `info [type] <item>`                                 |                             | Fetch one item; the type can be omitted for URIs and URLs.                       |
| `library list <tracks\|albums\|shows\|episodes>`     | `lib ls`                    | Saved items (`--limit`, `--offset`).                                             |
| `library save\|remove <tracks\|albums> <id...>`      | `add` / `rm`                | Save or remove items by reference.                                               |
| `playlist list`                                      | `pl ls`                     | Playlists you own or follow.                                                     |
| `playlist tracks <playlist>`                         | `show`                      | Items in a playlist (`--limit`, `--offset`).                                     |
| `playlist create <name...>`                          |                             | Private unless `--public`; `--description`.                                      |
| `playlist add <playlist> [item...\|search text]`     |                             | Add items; without items, the current track. `--position`.                      |
| `playlist remove <playlist> [item...]`               | `rm`                        | Remove every occurrence; without items, the current track. No search text.      |
| `playlist replace <playlist> <item...>`              |                             | Replace all items (at least one required).                                       |
| `playlist delete <playlist> --yes`                   | `unfollow`                  | Unfollow (Spotify's delete). Refuses without `--yes`.                            |
| `device list`                                        | `ls`                        | Online devices; `*` marks the active one.                                        |
| `device transfer <device>`                           | `set`, `switch`, `use`      | Move playback (`--no-play` to keep it paused).                                   |
| `user me` / `top-tracks` / `top-artists` / `history` |                             | Profile, top items (`--time-range short\|medium\|long`), recently played.        |
| `auth setup` / `login` / `status` / `logout`         |                             | Manage the login; `auth status` exits 3 when not logged in.                      |

Controlling playback requires Spotify Premium. Spotify's API cannot remove
items from the queue or clear it.

## Scripting and agents

- `--json` on any command prints JSON on stdout. Read commands return Spotify
  objects (search supports up to 10 results per page; history uses timestamps and cursors).
  Offset-based lists include `items`, `total`, `limit`,
  and `offset`. State-changing commands return `{"ok": true, "message": "...", ...}`
  with the URIs involved.
- Errors go to stderr as `error: <message>`, with a hint on how to fix it.
  With `--json` they are `{"ok": false, "error": {"message", "exit_code", "reason", "status"}}`,
  where `reason` is `no_active_device`, `premium_required`, `not_found`,
  `rate_limited`, `quota_exceeded`, `usage`, `auth`, or `network` when one applies.
- When `queue add` stops partway through a list, its JSON error includes
  `queued_uris` (confirmed additions) and `failed_uri` (the first unconfirmed item).
- `-q/--quiet` suppresses confirmation messages.
- Empty results print `No results.` to stderr with exit status 0.
- Rate-limited requests (HTTP 429) are retried automatically after a short wait. An exhausted account quota returns immediately.

| Exit code | Meaning                                                         |
| --------- | --------------------------------------------------------------- |
| 0         | Success                                                         |
| 1         | Spotify or other failure (no device, not Premium, not found, …) |
| 2         | Usage error: unknown command, bad flag, or invalid argument     |
| 3         | Not logged in, session expired, or no client ID configured      |
| 4         | Network error or timeout                                        |

## Build

```sh
go build -o spoti .
```

Run the automated checks with:

```sh
go test ./...
go vet ./...
```
