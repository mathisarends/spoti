# Usability-Review: spoti CLI

Bewertung aus zwei Perspektiven, mit Schwerpunkt auf **Agents als primäre Nutzer**.
Alle Befunde unten wurden gegen den echten Account ausgeführt (Build von `main`,
eingeloggt), nicht aus dem Code abgeleitet.

**Kurzfassung:** Die Command-Taxonomie ist gut — flach, vorhersagbar, `noun verb`,
gute `--help`-Texte. Ein Agent findet den richtigen Befehl auf Anhieb. Was fehlt, ist
die Schicht darunter: **Output ist nicht zurück in Input steckbar, Erfolg ist nicht
zuverlässig von Nicht-Erfolg unterscheidbar, und Wiederholung eines Befehls ist nicht
sicher.** Das sind genau die drei Eigenschaften, von denen ein Agent-Loop lebt.

Note für Agents: **6/10** — bedienbar, aber jede zweite Kette braucht einen Umweg.
Note für Menschen: **7.5/10** — angenehm knapp, ein paar Fallen.

---

## Blocker (würde ich zuerst fixen)

### 1. Der eigene Output wird von den eigenen Befehlen nicht akzeptiert

Das ist der wichtigste Befund. Identifier werden in drei verschiedenen Formaten
ausgegeben und in zwei verschiedenen Formaten erwartet — inkonsistent über Befehle
hinweg:

| Befehl | gibt aus | erwartet |
| --- | --- | --- |
| `search track` | `spotify:track:2JiDi…` (URI) | — |
| `library list tracks` | `spotify:track:0cr2…` (URI) | — |
| `library save/remove tracks` | — | **bare ID** |
| `playlist list` | `0lwwz7…` (bare ID) | — |
| `playlist add/remove` | — | **URI** |
| `playlist tracks` | *gar keinen Identifier* | bare ID |
| `device list` | bare ID | bare ID ✅ |
| `user top-artists` / `user history` | *gar keinen Identifier* | — |

Konkret reproduziert:

```console
$ spoti library list tracks --limit 3
spotify:track:0cr2WSBR1kbtcUR3MPC09T  You — Nohr
...
$ spoti library remove tracks spotify:track:0cr2WSBR1kbtcUR3MPC09T
error: spotify api error (400): Invalid base62 id     # exit 1
```

Die CLI frisst nicht, was sie ausspuckt. Für einen Agent bedeutet das: jede
Pipeline `list → act` ist ein Rate-Spiel, und der Fehler ("Invalid base62 id")
sagt nicht, dass das Format falsch ist. Umgekehrt genauso:
`playlist add <id> 3BpJv2QgEQ8w71URXFGdXT` → derselbe nichtssagende 400er.

**Fix:** Ein einziger Normalisierer an der Eingabe, der bare ID, `spotify:x:ID` und
`https://open.spotify.com/x/ID` gleichermaßen akzeptiert; auf der Ausgabeseite
überall die volle URI. Dann ist jede Ausgabe wieder Eingabe.

Nebeneffekt desselben Problems, auch für Menschen relevant — die URL, die man in der
Spotify-App per "Copy link" bekommt, funktioniert nicht:

```console
$ spoti play "https://open.spotify.com/track/2JiDi0qAXsPwhPqA2qaKGt"
error: spotify api error (400): Non supported context uri
```

Ursache: `playback.go:27` entscheidet per `strings.Contains(uri, ":track:")` zwischen
Track und Context. Eine https-URL enthält das nicht, landet als ContextURI und
produziert eine Fehlermeldung, die in die falsche Richtung zeigt.

### 2. `playlist tracks` gibt keine Identifier aus → Sackgasse

```console
$ spoti playlist tracks 0haRm5PQZoGVficPN9kZVj
1. Bohemian Rhapsody — Queen
2. You — Nohr
```

Der naheliegendste Agent-Task überhaupt ("entferne Track X aus Playlist Y") ist
damit nicht ausführbar: `playlist remove` will URIs, `playlist tracks` liefert
keine. Der Agent muss über `search` raten und trifft dabei mit hoher
Wahrscheinlichkeit eine andere Version desselben Songs (mein `search track
"bohemian rhapsody"` lieferte auf Platz 2 und 3 eine Techno-Version und ein
Musical-Cover). Gleiches gilt für `user top-artists`, `user top-tracks` und
`user history` — reine Namenslisten.

### 3. Wiederholte Befehle sind nicht idempotent

```console
$ spoti pause
Paused.                                                        # exit 0
$ spoti pause
error: spotify api error (403): Player command failed: Restriction violated   # exit 1
```

Identisch bei `play`. Ein Agent, der nach einem Timeout retryt oder der
defensiv "erst pausieren, dann X" macht, bekommt einen harten Fehler für einen
Zustand, der bereits korrekt ist. `pause` bei schon-pausiert sollte exit 0 und
"Already paused." sein. Der 403 sollte in eine verständliche Meldung übersetzt
werden — "Restriction violated" ist für den Aufrufer bedeutungslos.

### 4. Falscher Erfolg: Befehle melden "erledigt" ohne etwas zu tun

```console
$ spoti playlist remove <id> spotify:track:<track der nicht drin ist>
Removed.                                                       # exit 0
```

Der Track war nicht in der Playlist. Ein Agent hat keine Möglichkeit,
"entfernt" von "war gar nicht da" zu unterscheiden — und damit keine Möglichkeit,
seine eigene Arbeit zu verifizieren. Besser: die Zahl der tatsächlich betroffenen
Items ausgeben (`Removed 0 of 1.`).

Verwandt, ebenfalls verifiziert: `playlist remove` löscht **alle** Vorkommen eines
Tracks. Ich hatte denselben Track zweimal in der Playlist, ein `remove` hat beide
entfernt, ohne Hinweis.

### 5. `library list` schluckt ungültige Typen still

```console
$ spoti library list bogus
                                                               # keine Ausgabe, exit 0
```

Das `switch` in `library.go:27` hat keinen `default`-Zweig. `library save`,
`library remove` und `info` machen es richtig (klare Meldung, exit 1) — nur hier
fehlt es. Für einen Agent ist "exit 0, leere Ausgabe" das schlimmstmögliche
Signal: es sieht aus wie "es gibt nichts", nicht wie "du hast dich vertippt".

Nebenbei: `ValidArgs` ist an mehreren Commands gesetzt, wirkt aber nur für Shell-
Completion, weil `Args` nicht `cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs)`
ist. Die Validierung, die man dort vermutet, findet nicht statt — deshalb ist der
Bug oben überhaupt möglich.

---

## Wichtig für Agents

### 6. Kein maschinenlesbares Output-Format

Es gibt nirgends `--json` / `--output`. Der Agent muss das
Menschenformat parsen, und das ist über Befehle hinweg nicht einheitlich:

```
spotify:track:2JiDi…  Bohemian Rhapsody — Queen        # zwei Spaces
0lwwz7…  Meine Playlist Nr. 18 (0 tracks)              # zwei Spaces + Suffix
1. G Wagon — Gzuz                                      # Nummer + Punkt
Device: MATHISPC | Shuffle: true | Repeat: off         # Pipes
5f29e8…  Computer   MATHISPC  vol=100% (active)        # drei Spaces mittendrin
```

Dazu kommt: das Trennzeichen zwischen Titel und Artist ist ein Em-Dash (`—`), der
auch in Songtiteln vorkommt ("Bohemian Rhapsody - Techno Version" hat schon einen
Bindestrich drin). Feldweises Splitten ist damit nicht sicher.

Ein `--json` an jedem lesenden Befehl (mit stabilen Feldnamen: `uri`, `id`, `name`,
`artists[]`) würde die Agent-Tauglichkeit am stärksten heben — mehr als jeder
einzelne andere Punkt hier außer #1.

### 7. `status` liefert zu wenig, um darauf aufzubauen

```console
$ spoti status
Playing: NIGHT TRAIN FOR SPACE — Uppermost
Device: MATHISPC | Shuffle: true | Repeat: off
```

Es fehlen: **Track-URI**, Position, Dauer, Device-ID, Volume. Folge: "Speicher den
Song, der gerade läuft" ist nicht ausführbar, obwohl `library save` existiert — es
gibt keinen Identifier für "gerade läuft". Ebenso: `seek` relativ ("30 Sekunden vor")
ist unmöglich ohne aktuelle Position. Und `--device` will eine ID, die `status`
nicht ausgibt (nur den Namen).

### 8. Leere Ergebnisse sind nicht von Fehlern unterscheidbar

```console
$ spoti search track "zzzqqqxxjjnonsense12345"
                                                               # nichts, exit 0
```

Gleiches Bild bei leerer Playlist, leerer Library. Kombiniert mit #5 ist "keine
Ausgabe" hier maximal überladen: es kann heißen *nichts gefunden*, *ungültiges
Argument*, oder *Bug*. Ein `No results.` auf stderr (damit Pipes sauber bleiben)
löst das.

### 9. Stille Erfolge bei der Hälfte der Playback-Befehle

`play` und `pause` bestätigen ("Playing." / "Paused."). `next`, `prev`, `seek`,
`volume`, `shuffle`, `repeat` geben **nichts** aus und beenden mit 0. Für einen
Agent ist unklar, ob der Befehl gewirkt hat — insbesondere weil bei diesen Befehlen
auch der neue Zustand nicht zurückkommt. Einheitlich machen: entweder alle
bestätigen (`Volume set to 50.`), oder alle den resultierenden Zustand ausgeben.

### 10. Fehlerausgabe ist doppelt

Jeder Fehler erscheint zweimal auf stderr:

```
Error: spotify api error (400): Invalid base62 id
error: spotify api error (400): Invalid base62 id
```

Cobra druckt ihn, und `root.go:20` druckt ihn nochmal. `SilenceUsage: true` ist
gesetzt, `SilenceErrors: true` fehlt. Kosmetisch für Menschen, aber ein Agent, der
stderr auswertet, sieht zwei Fehler wo einer ist — und bei einem `unknown command`
steht die Usage-Zeile mittendrin.

### 11. Kein Paging, `--limit` ohne dokumentierte Obergrenze

```console
$ spoti search track queen --limit 100
error: spotify api error (400): Invalid limit
$ spoti search track queen --limit 0
error: spotify api error (400): Invalid limit
```

Das Spotify-Maximum (50) steht weder im Help-Text ("max results") noch wird es
clientseitig geprüft. Es gibt außerdem **kein `--offset`** — der Offset ist überall
im Code auf `0` festgenagelt (`playlist.go:23`, `library.go:29` etc.). Damit sind
Playlists >50 Tracks und Libraries >50 Einträge schlicht nicht vollständig lesbar,
weder für Agent noch Mensch. Entweder `--offset` freilegen oder intern auto-pagen.

---

## Kleinere Punkte

### 12. Zu lockeres Argument-Parsing verschluckt Tippfehler

```console
$ spoti seek 5000abc      # exit 0, springt auf 5000ms
$ spoti volume "50%"      # exit 0, setzt 50
```

`fmt.Sscanf` mit `%d` bricht bei Rest-Text nicht ab. Für einen Agent, der Werte aus
Text zusammenbaut, heißt das: eine falsch geparste Eingabe wird still
umgedeutet statt abgelehnt. `strconv.Atoi` auf den kompletten String wäre korrekt —
und `volume` sollte den Bereich 0–100 selbst prüfen, statt einen Roundtrip für einen
400er zu machen.

### 13. `playlist replace` ohne URIs leert die Playlist kommentarlos

```console
$ spoti playlist replace <id>
Replaced.                                                      # exit 0, Playlist leer
```

`Args: cobra.MinimumNArgs(1)` erlaubt das bewusst — aber es ist der destruktivste
Befehl der CLI, und er ist genau der, den ein Agent aus Versehen auslöst, wenn seine
URI-Liste leer war (z.B. weil ein vorheriger `search` nichts fand, siehe #8). Ein
`--yes` verlangen oder auf `MinimumNArgs(2)` gehen und Leeren über ein explizites
`playlist clear` anbieten.

### 14. Fehlende Befehle für sonst runde Workflows

- **Kein `playlist delete` / `unfollow`.** Meine Test-Playlist `spoti-qa-test`
  (`0haRm5PQZoGVficPN9kZVj`, leer) liegt noch in deinem Account — ich konnte sie mit
  der CLI nicht wieder loswerden. Ein Agent, der eine Playlist anlegt, kann nicht
  aufräumen.
- **Kein `spoti play --track/--album`-Disambiguierung** außer über die URI-Form.
- **Kein `queue show --limit`** — gibt immer die volle Queue aus.
- `device transfer --play` hat Default `true`; als Bool-Flag heißt das, `--play`
  allein ist wirkungslos und nur `--play=false` tut etwas. Verwirrend; besser
  `--no-play` als Default-false-Flag.

### 15. Für Menschen fehlt Kontext, den die API schon liefert

`info track <id>` gibt nur `Titel — Artist (Album)` aus. Dauer, Release-Jahr,
Popularität, explicit-Flag sind alle im Response enthalten. Wenn man `info` extra
aufruft, will man normalerweise mehr wissen als in der Suchliste stand — aktuell
bekommt man weniger (die Suchliste hatte wenigstens die URI).

---

## Was gut ist

- **Command-Taxonomie.** `noun verb` durchgehend, flach, keine Überraschungen. Ich
  habe kein einziges Mal `--help` gebraucht, um den *richtigen* Befehl zu finden —
  nur um die Flags zu sehen. Das ist für einen Agent viel wert.
- **Help-Texte** sind kurz und nennen die zulässigen Werte in der Usage-Zeile
  (`<track|album|artist|…>`). Ein Agent kann daraus die Aufrufe korrekt bauen.
- **Exit-Codes** sind bei echten Fehlern konsistent 1 (die Ausnahmen sind oben als
  Befunde gelistet, aber der Normalfall stimmt).
- **`search` gibt URIs mit aus** — genau richtig, das sollte das Vorbild für alle
  anderen lesenden Befehle sein.
- **Auth-Flow.** `auth status` ist explizit über Scopes, PKCE ohne Secret ist die
  richtige Wahl, Env-Fallback macht die CLI in Containern/CI benutzbar.
- **Fehler-Prefix `spotify api error (400):`** trennt sauber zwischen API-Fehler und
  CLI-Fehler. Das hilft beim Einordnen, sobald das Doppel-Print (#10) weg ist.

---

## Priorisierung

1. `--json` an allen lesenden Befehlen (#6) — hebt am meisten auf einmal
2. Identifier-Normalisierung rein + URIs überall raus (#1, #2)
3. Idempotenz bei `play`/`pause` + verständliche 403-Meldung (#3)
4. `default`-Zweig in `library list`, `SilenceErrors`, striktes Zahlen-Parsing (#5, #10, #12)
5. `status` um URI/Position/Device-ID erweitern (#7)
6. `--offset` bzw. Auto-Paging (#11)
7. `playlist delete` (#14)
