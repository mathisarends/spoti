# spoti

An agent-first Spotify CLI, backed by the official Spotify Web API instead of
cookie scraping: a small, uniform command set that behaves predictably. API
coverage follows [spotifyify](https://github.com/mathisarends/spotifyify).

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

   A local `.env` can supply those settings plus `SPOTI_CONFIG_DIR`.
   Setup writes explicitly supplied settings to the config file. Environment
   overrides apply at runtime and take precedence over stored settings.
   The login callback uses a local HTTP loopback address with an explicit port.
   All auth commands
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
spoti catalog search "bohemian rhapsody" --type track
spoti player play spotify:track:4u7EnebtmKWzUH433cf5Qv
spoti player set --volume 40 --shuffle on
spoti player seek 1m30s
spoti library add --current
spoti queue add spotify:track:4u7EnebtmKWzUH433cf5Qv
spoti playlist list                       # find the playlist's URI
spoti playlist add spotify:playlist:37i9dQZF1DXcBWIGoYBM5M --current
spoti device list                         # find the device's ID
spoti device transfer 0d1841b0976bae2a3a310dd74c0f3df354899bc8
```

## Rules

1. **Only `catalog search` takes free text.** Everything else takes a Spotify
   URI or `https://open.spotify.com` URL, and devices are always IDs. Look them
   up with `catalog search`, `playlist list`, or `device list` first.
2. **Nothing is guessed.** A command acts on exactly what it was given. The
   playing item is used only with `--current`, and no device is ever picked on
   your behalf.
3. **All input is validated before anything changes.** `playlist replace` and
   `playlist delete` additionally require `--yes`.
4. **Every command answers in the same JSON envelope** with `--json`.
5. **Commands set a state instead of toggling it**, and units are explicit:
   `90s` or `1m30s`, volume `0..100`, `on` or `off`.

There are no aliases, and flags mean the same thing on every command.

## Commands

| Command                                            | What it does                                                        |
| -------------------------------------------------- | ------------------------------------------------------------------- |
| `player status`                                    | What is playing, where, and with which settings                     |
| `player play <ref...>`                             | Play tracks and episodes, or one album, artist, or playlist         |
| `player resume` / `pause`                          | Reach that state; `already` tells whether it was already there      |
| `player next` / `prev`                             | Skip forward or back                                                |
| `player seek <position>`                           | Jump to an absolute position                                        |
| `player set`                                       | `--volume 0..100`, `--shuffle on\|off`, `--repeat off\|track\|context` |
| `queue list`                                       | Items that play next                                                |
| `queue add <ref...>`                               | Append tracks or episodes                                           |
| `catalog search <query> --type <type>`             | Search by text; supports filters such as `artist:` and `year:`      |
| `catalog get <ref>`                                | One track, album, artist, playlist, show, or episode                |
| `catalog items <ref>`                              | What an album, artist, playlist, or show contains                   |
| `library list --type <type>`                       | Saved tracks, albums, shows, or episodes                            |
| `library add\|remove\|contains <ref...>\|--current` | Change or check what is saved                                       |
| `playlist list`                                    | Playlists you own or follow                                         |
| `playlist create <name>`                           | `--description`, `--visibility public\|private` (default private)   |
| `playlist update <playlist>`                       | `--name`, `--description` (clear with `--description=`), `--visibility` |
| `playlist add <playlist> <ref...>\|--current`      | Add items, at the end or at `--position`                            |
| `playlist remove <playlist> <ref...>\|--current`   | Remove every occurrence of items                                    |
| `playlist replace <playlist> <ref...> --yes`       | Overwrite the contents                                              |
| `playlist delete <playlist> --yes`                 | Remove the playlist from your library (Spotify has no real delete)  |
| `device list`                                      | Online devices                                                      |
| `device transfer <device-id>`                      | Move playback (`--no-play` preserves the playing or paused state)    |
| `user top --type track\|artist`                    | Most played, `--time-range short\|medium\|long`                     |
| `user history`                                     | Recently played tracks                                              |
| `auth setup` / `login` / `status` / `logout`       | Manage the login; `status` fails with `not_logged_in`               |

Player and queue commands that change something take `--device <id>`; without it
they act on the active device. If there is none, the error lists the online ones.

Controlling playback requires Spotify Premium. Spotify's API cannot remove items
from the queue, and lists only the items of playlists you may access.

## JSON contract

`spoti --help --json` returns the whole command tree with arguments, flags, and
the effect of every command: `read`, `idempotent`, or `non_idempotent`. It works
on every command. Each command lists its local and inherited flags. A boolean
flag that changes the command's effect declares `effect_when_true`. Asking for
help with that flag enabled shows the resulting effect on the command itself.

Success goes to stdout, errors go to stderr:

```json
{"ok": true, "data": {}}
{"ok": false, "error": {"code": "not_found", "message": "...", "retryable": false, "applied": []}}
```

- **Lists** are always `{"items": [], "next": null, "total": null}`. Pass `next`
  unchanged as `--cursor` for the following page; `null` means there is none.
  `total` is `null` when Spotify reports none.
- **Items** always carry `type`, `uri`, and `name`, plus fields that depend only
  on the type. An `uri` can be passed to other commands as is.
- **Changes** echo what they acted on: `uris`, `playlist_uri`, `device_id`.
- **`retryable`** means repeating the exact same call is safe and may succeed. It
  is `false` after a timeout of a `non_idempotent` command, or of any change
  made with `--current`, since the item may have changed in the meantime.
- **`applied`** lists the changes confirmed before the failure, in input order.
  For URI batches, `unconfirmed` lists the attempted URIs whose outcome is
  unknown and is omitted when empty. For `queue add A B C`, if `applied` is
  `[A]` and `unconfirmed` is `[B]`, check the queue before resending B. C was
  never attempted. Count entries by position when the input contains duplicates.
- `auth login --json` first writes `{"consent_url": "..."}` to stderr, then waits.

Rate-limited requests are retried after a short wait. An exhausted account quota
returns immediately.

| Exit code | `code`                                                                                                                                                                                                                               |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1         | `no_active_device`, `device_not_found`, `nothing_playing`, `unsupported_item`, `premium_required`, `restricted`, `forbidden`, `not_found`, `rate_limited`, `quota_exceeded`, `api_error`, `internal` |
| 2         | `usage`, `confirmation_required`                                                                                                                                                                                                     |
| 3         | `not_configured`, `not_logged_in`, `login_failed`                                                                                                                                                                                    |
| 4         | `network`                                                                                                                                                                                                                            |

Without `--json`, output is plain text, errors are `error: <message>`, and
`--quiet` suppresses confirmations.

## Migrating from 0.x commands

| Before                                         | Now                                                                  |
| ---------------------------------------------- | -------------------------------------------------------------------- |
| `play <search text>`                           | `catalog search <query> --type track`, then `player play <uri>`      |
| `play`, `resume`                               | `player resume`                                                      |
| `pause`, `next`, `prev`, `seek`, `status`      | `player ...`                                                         |
| `toggle`                                       | `player status`, then `player pause` or `player resume`              |
| `volume`, `shuffle`, `repeat` with a value     | `player set --volume`, `--shuffle`, `--repeat`                       |
| `volume`, `shuffle`, `repeat` without a value  | `player status`                                                      |
| `volume +5`, `seek +30s`                       | Read `player status`, then set the absolute value                    |
| `like` / `unlike`                              | `library add` / `library remove`, with `--current` or references     |
| `queue show`                                   | `queue list`                                                         |
| `search <type> <query>`                        | `catalog search <query> --type <type>`                               |
| `info <item>`                                  | `catalog get <ref>`                                                  |
| `playlist tracks <playlist>`                   | `catalog items <ref>`                                                |
| `library list tracks`                          | `library list --type track`                                          |
| `library save tracks <id>`                     | `library add <ref>`                                                  |
| `playlist create --public`                     | `playlist create --visibility public`                                |
| `user me`                                      | `auth status`                                                        |
| `user top-tracks` / `top-artists`              | `user top --type track` / `--type artist`                            |
| `--offset`                                     | `--cursor` with the `next` value of the previous page                |
| Device names, `SPOTI_DEVICE`                   | `--device <id>`                                                      |
| `error.exit_code`, `error.reason`              | The process exit code, `error.code`                                  |

## Build

```sh
go build -o spoti .
```

Run the automated checks with:

```sh
go test ./...
go vet ./...
```
