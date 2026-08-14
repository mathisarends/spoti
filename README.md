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
| `playlist` | `list`, `tracks`, `create`, `add`, `remove`, `replace`                 |
| `user`     | `me`, `top-tracks`, `top-artists`, `history`                           |
| `device`   | `list`, `transfer`                                                     |

Run `spoti <command> --help` for flags on any command.

## Build

```sh
go build -o spoti .
```
