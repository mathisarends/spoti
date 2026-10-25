---
name: spoti
description: Control the user's Spotify with the spoti CLI - play, pause, skip, search, change volume, queue songs, like tracks, manage playlists, switch devices, and report what is playing. Use whenever the user asks to play music or podcasts, control playback, asks "what's playing", or wants to change their Spotify library, playlists, or devices.
---

# Controlling Spotify with spoti

`spoti` drives the user's Spotify account through the official Web API.
Run one command per intent. Most requests need exactly one call.

## Recipes

| User says                               | Run                                               |
| --------------------------------------- | ------------------------------------------------- |
| "play Bohemian Rhapsody"                | `spoti play bohemian rhapsody`                    |
| "play some Daft Punk"                   | `spoti play daft punk -t artist --shuffle`        |
| "play the album Discovery"              | `spoti play discovery -t album`                   |
| "play my Road Trip playlist"            | `spoti play road trip -t playlist`                |
| "play the latest Lex Fridman episode"   | `spoti play lex fridman -t show`                  |
| "pause" / "resume" / "play/pause"       | `spoti pause` / `spoti play` / `spoti toggle`     |
| "skip" / "go back"                      | `spoti next` / `spoti prev`                       |
| "louder" / "quieter" / "volume 30"      | `spoti volume +10` / `spoti volume -10` / `spoti volume 30` |
| "jump to 1:30" / "skip 30 seconds"      | `spoti seek 1:30` / `spoti seek +30s`             |
| "shuffle on" / "repeat this song"       | `spoti shuffle on` / `spoti repeat track`         |
| "what's playing?"                       | `spoti status`                                    |
| "I like this song"                      | `spoti like`                                      |
| "queue Mr. Brightside"                  | `spoti queue add mr brightside`                   |
| "what's next in the queue?"             | `spoti queue show --limit 5`                      |
| "add this song to Road Trip"            | `spoti playlist add "Road Trip"`                  |
| "add Africa by Toto to Road Trip"       | `spoti playlist add "Road Trip" africa toto`      |
| "remove this song from Road Trip"       | `spoti playlist remove "Road Trip"`               |
| "make a playlist called Focus"          | `spoti playlist create Focus`                     |
| "play on the kitchen speaker"           | `spoti device transfer kitchen`                   |
| "which speakers are there?"             | `spoti device list`                               |
| "what have I been listening to?"        | `spoti user history` / `spoti user top-tracks --time-range short` |

Search text needs no quotes. Quote playlist names that contain spaces when
more arguments follow them.

## How arguments resolve

- **Items** are a `spotify:` URI, an `open.spotify.com` URL, a 22-character ID,
  or search text. Search text uses the top hit of `-t/--type` (`track` by
  default; also `album`, `artist`, `playlist`, `show`, `episode`). The
  confirmation names what was picked, so tell the user what is now playing.
- **Playlists** match the exact name of one of the user's playlists,
  case-insensitively. `play -t playlist <name>` tries the user's playlists
  first and then searches the catalog.
- **Devices** (`--device`, `device transfer`) match by ID, exact name, or a
  unique part of the name. `SPOTI_DEVICE` sets a default.
- Commands without an item act on what is playing: `like`, `unlike`,
  `playlist add <playlist>`, and `playlist remove <playlist>`.

If the request is ambiguous ("play something relaxing"), search first
(`spoti search playlist chill --limit 5`) and pick a fitting result, or ask.
Use `spoti search track <title> artist:<name>` to pin down a specific version.

## Output and errors

- Plain output is short and readable; pass it on to the user directly.
- Add `--json` when you need to parse results: lists are Spotify paging
  objects (`items`, `total`). Changes return
  `{"ok":true,"message":...,"uri":...}`. `spoti status --json` returns
  `is_playing`, `progress_ms`, `item`, `device`, `shuffle_state`, and
  `repeat_state`.
- Errors go to stderr, and their message says how to fix them. With `--json`
  they look like `{"ok":false,"error":{"message","exit_code","reason"}}`.

| Exit | Meaning           | What to do                                                       |
| ---- | ----------------- | ---------------------------------------------------------------- |
| 0    | ok                | Report the confirmation.                                         |
| 1    | Spotify refused   | Check `reason` and the message (see below).                      |
| 2    | usage error       | Fix the command; see `spoti <command> --help`.                   |
| 3    | not logged in     | Ask the user to run `spoti auth login` (opens a browser). Don't retry. |
| 4    | network           | Retry once, then report.                                         |

The common `reason` values for exit 1 are:

- `no_active_device`: `spoti play` already falls back to the only online
  device. Otherwise run `spoti device list`, then retry with `--device <name>`.
  If no device is online, ask the user to open Spotify somewhere.
- `premium_required`: playback control needs Spotify Premium. Tell the user;
  nothing else will help.
- `not_found`: the item does not exist or is not available in the user's
  country.

## Ground rules

- `spoti playlist delete` needs `--yes`. Only run it after the user has
  explicitly confirmed deleting that specific playlist.
- `playlist replace` overwrites the whole playlist. Use it only when the user
  asked to replace the contents.
- Spotify cannot remove items from the queue or clear it. Say so instead of
  improvising.
- Don't poll `status` in a loop. One call after a change is enough, and
  usually not needed at all, because every change confirms itself.
