# Vito — notes for Claude Code

Vito is a personal voice-dictation daemon in Go with an embedded web UI.

## The UI is embedded in the binary

`web/web.go` uses `go:embed`, so editing `web/index.html` changes nothing until
the binary is rebuilt and the daemon restarted. That is automated: a PostToolUse
hook on `Write|Edit` (`.claude/settings.json` → `.claude/hooks/rebuild.sh`)
rebuilds `dist/vito` and restarts a daemon running from it after every edit.
Hooks run through Git Bash on Windows, where `rebuild.sh` hands over to
`rebuild.ps1` (`dist/vito.exe`). An installed Vito (AppImage, setup) is never
touched. If the UI seems not to change, check the hook ran — don't debug the
CSS first.

A test daemon next to the installed one needs its own config (and so its own
port): `XDG_CONFIG_HOME=<dir> dist/vito serve` with
`{"server":{"port":4599,"token":"…"}}` in `<dir>/vito/config.json`. It also
shows its own tray icon — stop it when done.

The user usually views the app as an installed PWA, which caches aggressively.

## The UI can also be downloaded

A release daemon serves a newer interface between releases: `internal/uibundle`
fetches `https://vito.talk/ui/ui.json` (+ `.sig`, ed25519) at start and every 6 h,
verifies it and the zip's sha256, unpacks to `<UserCacheDir>/vito/ui/<version>/`
and serves it from the next page load. The embedded `web.Files` is the fallback;
`/?ui=builtin` pins a browser to it, `/?ui=auto` releases it. Every UI handler
reads through `s.uiFS(r)` — never from `web.*` directly.

A `dev` build never serves a download (set `VITO_UI_URL` to test one), so local
edits stay visible. A bundle names the release it updates (`app`, default the
latest `v*` tag) and is served only by that exact version, so after the next
release the newer built-in interface wins until a bundle for it is published.
It also needs `min_api <= uibundle.API <= api`: **raise `uibundle.API` when the UI starts depending on something new in
the daemon**, or a published interface will call routes older daemons lack.

Publish with `pwsh -File scripts/publish-ui.ps1 [-Push]` (builds into
`../Vito-Web/ui` via `go run ./packaging/uibundle build`). The private key is
`~/.vito-signing/ui-ed25519.key` on the Windows build machine; losing it means
shipping a release with a new public key.

## Vito in the browser (vito.talk/app)

The same `index.html` runs without the app. When the page is not served by the
daemon, `__VITO_TOKEN__` is still the placeholder; then `STANDALONE` is true,
`standalone/backend.js` answers every `api()` call and stands in for the
WebSocket (localStorage for config, history and day sums), and
`standalone/whistle-worker.js` runs Whistle as WebAssembly, cut at pauses like
`internal/stt/whistle_stream.go` (the engine's own streaming mode is ~2× slower
than realtime in WASM). Its stats/streaks/achievements are ports of
`internal/history` — keep them in step. Settings that need the app are hidden by
CSS under `.standalone`; `.web-only`/`.helper-only` swap text.

Asset URLs in `index.html` must stay **relative** (`i18n/…`, not `/i18n/…`): the
browser version lives under `/app/`.

Build the site with `go run ./packaging/uibundle app -out <dir>` (adds the
default config, the achievement list and the pinned needle WASM). Test it
locally by serving `<dir>` under `/app/` and opening it in headless Edge with
`--use-file-for-fake-audio-capture=<wav>` as the microphone.

From the browser to the app: the daemon answers `GET /api/hello` to
`https://vito.talk` only (plus `VITO_WEB_ORIGIN`), and `POST /handover` parks
the browser's data for the app's own page to confirm (`internal/server/handover.go`,
`history.Import`, idempotent per source).

## Sync

`internal/cloudsync` syncs through a **folder** the user's own sync app keeps
the same everywhere (Dropbox, OneDrive, Nextcloud, iCloud Drive, Syncthing, a
network share) — no accounts, tokens or server. `Candidates()` finds the usual
folders; `PickFolder` opens the system's picker. Vito works in `<folder>/Vito
Sync`, writing beside the target and renaming into place.

Each computer writes only `devices/<id>.json` and `history/<id>/<yyyy-mm>.json`
and imports the others' (`history.Import` with `SyncSource`), so a sync app
never sees two computers change one file. Entries taken over are marked by
`origin` and never re-shared. The device file also carries all day_stats
columns (costs, Assist, uploads), the user's deletions and star changes
(`sync_deleted`/`sync_favorite`; automatic pruning is not synced), and the
dictionary (with its text snippets) and cleanup rule sets (newest wins after a
first merge).

## Colour themes

`ui.accent` ("" Vito default, coral & violet; `ocean`; and the community
schemes `catppuccin`, `tokyo-night`, `nord`, `gruvbox`, `rose-pine`,
`kanagawa`, `everforest`, `ristretto`, `solarized`, `flexoki`, `dracula`; and the high-contrast `hc` and `hc-bw` (no colour: white on black, black on white), which set their accent per side)
sets `data-accent` on `<html>`. The community schemes bring their own light
and dark surfaces (Latte/Mocha, Day/Night, …) and keep their names
untranslated (`b:1` in `ACCENTS`); only "Vito default" and "Ocean" go
through `t()`. Each theme overrides only the
palette tokens (`--coral`, `--violet`, `--violet-l`, `--coral-l`, `--acc-l`,
`--acc-d`, `--ink-l`); everything else derives from them. Use those tokens,
never a brand hex. Errors and recording use `--danger*`, which no theme
changes. Canvases and the cursor images read the colours with `accentHex()` /
`trGlowColors()`. The pill draws the same palettes from `internal/pill/accent.go`
— keep the two in step.
The desktop themes follow the shell's own colours: `dms` Dux Modular Shell, formerly DankMaterialShell
(`~/.cache/dms/dms-colors.json`, `~/.cache/DankMaterialShell/` before 2.2, Material roles per side, only
while a `dms-<pid>.pid` in `$XDG_RUNTIME_DIR` is alive) and `omarchy` the
active Omarchy theme (`current/theme/colors.toml` under `~/.local/state/omarchy`
or, before Omarchy 3, `~/.config/omarchy`; one side, mapped onto the same
roles, the other side gets the accents only); `windows` and `macos` the
system's accent colour (Windows' `Explorer\Accent\AccentPalette`, Dark1 on the
light side and Light2 on the dark one; macOS' `AppleAccentColor` through
`defaults`, mapped onto AppKit's accent colours, untested without a Mac), each
on the system's own greys, and a change of accent counts as a scheme change
for the pill, tray and window icon (`desktopcolors.SystemKey`). `internal/desktopcolors` reads
them, `GET /api/desktop-colors` lists what is available, and the page maps the
roles onto the tokens in a generated `<style id="desk-accent">`
(`writeDeskStyle`), offering a theme only where its shell runs,
with text and switch knobs on primary in `on_primary` (`--on-grad`,
`--toggle-knob`; `desktopcolors.readable` makes it 4.5:1 for every shell), right after
Vito's own; the pill builds its palette from the same roles.

## Backgrounds

`ui.backdrop` ("" plain; `gradient`, `aurora`, `sunrise`, `waves`, `bubbles`,
`grid`, `dots`, `stripes`, `ripples`, `contours`, `confetti`) sets `data-backdrop` on
`<html>` and `data-bd` on `#backdrop`, a fixed layer behind the app. The
`.bd[data-bd]` rules draw it from the palette tokens only (so every colour
theme works, stronger by `--bd-k` on dark) and also draw the picker's swatches,
scaled by `--u`. Only transforms animate (aurora, waves, bubbles), and nothing
under reduced motion. Theme, colours, font, background and the Vito cursor
live on their own settings tab, Appearance (`data-sec="appearance"`).
`ui.radius` ("", `minimal`, `none`) sets `data-radius` on `<html>`: one
`!important` override caps every element's corners at 3px or squares them,
so new CSS needs no part in it (`.spinner` and the picker's `.rad-sw` are
left out). The pill, its cards and the island cap their surfaces the same
way (`corner()` in `internal/pill/corners.go`); icons keep their shapes.
`ui.gradient` ("", `medium`, `subtle`, `none`) moves the cool end of every
colour theme towards the warm end (0, .4, .75, 1 — `none` is one flat colour):
`writeGradStyle` reads the theme's own tokens and lays the mixed `--violet`,
`--violet-l`, `--grad`, `--acc-l`/`--acc-d` over them in `<style id="grad-mix">`
(`!important`, rewritten by every `applyTheme`); `hc-bw` is left alone. The pill
and the icons mix the same fractions (`pill.SetGradient`, `graded`); the
window gets it with the theme message.
`ui.density` ("", `compact`, `spacious`) sets `data-density`, which sets
`--dn` (.65 / 1.3): the page's margins, the cards' padding and gaps, fields,
toggles, history rows and the line height are written as
`calc(Npx * var(--dn, 1))` — do the same for new spacing of that kind.
`ui.reduce_motion` sets `data-motion="reduce"`, on top of the system's
setting: animations and transitions end at once; scripts ask
`reducedMotion()`, never `matchMedia` directly. The pill follows it too
(`internal/pill/motion.go`: `step` jumps, `Frame.T` holds).

## The settings page: basic or all, and search

`ui.settings_all` (unset = basic) picks between the basic settings and all of
them (Basis/Alles in the page head). Whatever is marked `data-adv` — a card,
a toggle, or a `<div data-adv>` around a label and its control — shows only
under "All"; a section with more says so at its foot (`syncSetMore`). Mark a
new setting `data-adv` unless a newcomer needs it. The search box (and
Ctrl+F on that page) shows every section's cards whose rendered text, help
tip or section name holds all the words, basic or not, and marks the short
lines that match (`runSetSearch`).

## Typefaces

`ui.font` ("" Sora with Baloo 2 for headings; `system`, `inter`, `atkinson`,
`noto-sans`, `nunito`, `literata`, `jetbrains-mono`, `noto-mono`) sets `data-font` on
`<html>`, which sets `--font-body` and `--font-head`; use those, never a font
name. The faces are `web/fonts-<font>-<subset>.woff2` (Fontsource, OFL, notices in
`fonts-licenses.txt`), each with a unicode-range: every script a font has
(latin-ext, Cyrillic, Greek, Vietnamese, Devanagari), fetched only when
used. Choose fonts without a Reserved Font Name (subsetting is a change)
and with wide coverage — Vito speaks 60 languages. The pill draws every
choice too, with golang.org/x/image, which reads neither WOFF2 nor variable
axes: `internal/pill/font/<font>-{regular,semibold,bold}.ttf` are static
cuts made by `scripts/pill-fonts.py` (pinned google/fonts commit) — rerun
it when a font is added. For `system`, `internal/pill/sysfont*.go` finds the
desktop's font (Segoe UI; SF; on Linux GNOME/Cinnamon/KDE's interface font
via `fc-match`). Each face is a `chainFace`: a character the chosen font
lacks comes from the system's font, then Sora. The faces are one `faceSet`
swapped whole (`fcs()`), never package variables.

## Dressing Vito up

`ui.outfit` maps a slot (`head`, `glasses`, `ears`, `neck`, `paint`) to a
piece in `VM_ACC` (`web/index.html`); `mascotSVG` draws the worn pieces into
the face or body group of every copy, `vmRedress` redraws them. `VM_UNLOCK`
says what opens each piece: free, a number of achievements, or one
achievement's id. The wardrobe sits on the achievements page. The pill's
`vito` style draws the same pieces from `internal/pill/outfit.json`, which
`node scripts/pill-outfit.mjs` writes from `VM_ACC` — rerun it after changing
a piece (`TestOutfitInStepWithPage` catches a missing one). `outfit.go`
reads only the SVG the pieces use; a new element or attribute needs it there.

## Feedback sounds

`assets/sounds/*.wav` are the original cues (start, done, cancel, command,
achievement, warn); `audio.sound_set` picks another voice from
`assets/sounds/<set>/` (`soft`, `glass`, `retro`, `tick`), made by
`python scripts/sounds.py`, which matches each clip's loudness to its
original. `assets.Sound(set, cue)` falls back to the original. The browser
version fetches the same files (`sounds/<set>/<cue>.wav`, written by
`packaging/uibundle app`).

## Dictionary dates and counts

Each correction and snippet carries `created` (unix ms), stamped by the PUT
`/api/config` handler (`Dictionary.StampCreated`: kept by key, now for a new
key, 0 for one from before). How often and when last each was applied lives in
the `dict_usage` table (`history.RecordDictUse`, fed by `ApplyUsed`/`MarkUsed`
in a dictation and an upload; part of a backup, not synced) and reaches the
page through `GET /api/dictionary/usage`. `web/standalone/backend.js` keeps the
same in localStorage.

## Dictionary suggestions

`internal/dictionary/suggest.go` reads the history's raw and cleaned text
side by side: a word-level diff gives the cleanup's repairs, and a repair
counts when both sides look or sound alike (`phonetic`, a rough Dutch/English
sound key), is more than spacing/hyphens/apostrophes (a split name joined
into one capitalised word still counts), and the cleanup replaces the word
in at least half the dictations it occurs in — that last rule is what drops
its own rephrasing ("kan je" → "kun je"). A repair seen once counts only for
a name. Ranking doubles when the intended word is also heard right
elsewhere. A second source, `variants.go`, compares the raw words with the
terms already in the dictionary (its intended spellings): sounding or
looking alike without a correction for them ("Pricelerper", "Kama Express"),
also where the cleanup left them wrong, which scores higher. Not a variant:
containing the term, a stretch with a common extra word ("de detectie"),
or the term with an ending more or less that is itself used often
("bijlage"). `GET /api/dictionary/suggestions` merges both (`Merge`, a
stock of 20, without words already corrected or turned down), `POST
…/dismiss` (table `dict_dismissed`, this computer only); the page shows
five above the corrections and fills up from the stock. The browser
version has the same in `backend.js` (`dictSuggest`, `dictVariants`) —
keep them in step. `VITO_SUGGEST_DIR=<copy of a config dir>
VITO_SUGGEST_CONFIG=<config.json> go test ./internal/history -run
TestSuggestRealHistory -v` prints them for a real history.
The corrections get a filter from more than 15 rows, and on Ctrl+F on the
Dictionary page at any count. Both cards show their count ("3 of 22" while
filtering), and a sticky bar under the page head jumps between them.

The cleanup gets only the corrections a transcript could need
(`dictionary.Relevant`, in `buildUserPrompt`; `dictRelevant` in
`backend.js`): a side in the text, or a stretch that looks or sounds like
one. On the user's history (41 corrections) that kept 0.44 per dictation
and never dropped one whose term the cleanup wrote.

The speech recognition gets the intended spellings beforehand
(`stt.hints`, nil = on): `resolveSTT` fills `STT.Terms` (never saved) from
`dictionary.Terms`, most used first, and each provider takes what fits
(`dictionary.Pick`) — Soniox `context.terms` (100; billed as text tokens),
AssemblyAI `keyterms_prompt` (streaming: 100 × ≤50 chars as a JSON array in
the URL, redialled without on a 400/422; async: 200 phrases of ≤6 words),
Whisper/Groq `prompt` (comma-separated, ≤500 chars ≈ its 224 tokens). Not
for Parakeet or Whistle.

## The program dictated into

`internal/frontapp` names the program with the keyboard when a dictation
starts (`frontapp.Current`, asked off the start path, read by
`session.appOf`): Windows the foreground process and its FileDescription
(a UWP app's own process, not ApplicationFrameHost); niri and Hyprland over
their IPC; X11 `WM_CLASS`; GNOME Vito's Shell extension (`App`, from version
6); KDE a KWin script Vito loads that reports the active window to
`talk.vito.Front` over D-Bus (as kdotool does); macOS `lsappinfo` (untested).
On Linux the name comes from the program's `.desktop` file. Only the
program, never a window title. The cleanup is told its name
(`cleanup.app_context`, nil = on; a line in `buildUserPrompt`), and
`cleanup.app_prompts` picks a rule set per program (`Cleanup.ForApp`) and
`injection.apps` the space and Enter after the text (`Injection.ForApp`, nil
field = general); `history.skip_apps` keeps a program's dictations out of
the history as privacy mode does (day statistics only, no recording, no text
in the notification; `History.Skips`). The settings tab Programs (`data-sec="apps"`, card
`#set-apps`) lists every program used with all three, "General (…)" = not
in the map; under each general setting `.app-over` names the programs set
differently. A program's name in the history or on the
dashboard (`.app-go`) opens its row there (`openAppRule`). Each entry keeps
the rule set it was cleaned with as `rules`/`rules_name`
(`cleanup.ActiveSet`; empty without a cleanup pass or for an Assist command). The
history keeps `app`/`app_id` per entry; `GET /api/apps` lists them with the
one in front now. The dashboard's Programs card reads `insights.apps` (per
period; two cells show a list, one the top share; not in the browser
version), and the secret App Hopper / Many Hands count programs with two
dictations or more (`Stats.Apps`). Icons: when a program is first seen in
front (`keepIcon`, again after a week) its icon is kept in
`<UserCacheDir>/vito/app-icons/<id>.png|svg` — Windows draws the exe's icon
at 64 px (`icon_windows.go`), Linux takes the `.desktop` file's `Icon=` from
hicolor or pixmaps, macOS has none yet. `GET /api/apps/icon/{id}?token=`
serves it (the token in the query: an `<img>` sends no header, and another
page must not probe which programs are used), cached a day plus a week
stale-while-revalidate; `appIcon()` in the page shows it once loaded (nothing
without one) and remembers loaded and missing ones. `app_prompts` is a map: `handlePutConfig` decodes it fresh,
as the outfit, or a removed program would stay.

## Text snippets

`dictionary.snippets` maps a spoken trigger ("mijn LinkedIn") to fixed text.
`internal/dictionary/snippets.go` swaps each trigger for a placeholder (`⟦1⟧`)
before the cleanup pass and the text in after (`Mark`/`Restore`), so the model
never rewrites it; `cleanup.SnippetNote` tells it to keep them. When the model
loses or doubles a placeholder, the raw transcript (with every snippet) is
pasted instead. `web/standalone/backend.js` has the same in JavaScript — keep
the two in step. Measured with Groq gpt-oss-120b: placeholders survive
self-corrections and letter layout (`rules_live_test.go`).

## Translations

The interface ships in 60 languages. English is the source language: the code
calls `t("<English string>")` and that English string *is* the lookup key. That
includes strings the Go side hands to the UI (the chart labels in
`internal/history/stats.go`).

**Every new user-facing string needs an entry in the inline `TR.nl` table in
`web/index.html`, in the same edit** — English key, Dutch translation —
including `title`, `aria-label` and `data-tip-text` attributes. That table is
the contract against which all 58 language files are checked; a string missing
from it can never be translated.

To fill the other languages, follow **`web/i18n/TRANSLATING.md`**: export the
work order with `pwsh -File scripts/i18n-missing.ps1 -Export`, run one subagent
per language (batches of at most 20) with the brief in
`scripts/TRANSLATION-BRIEF.md`, then verify with `pwsh -File
scripts/i18n-missing.ps1` — every language must report `missing 0`.

## Local speech recognition

Two ways to keep audio on the machine, both in `internal/stt` as the `openai`
provider (any endpoint speaking `POST /audio/transcriptions`):

- **Vito local** (`stt.provider = "local"`, `internal/localstt`): Vito downloads
  a pinned release of mudler's parakeet.cpp `parakeet-server` (one static
  binary per OS/arch/variant) plus the Parakeet TDT 0.6B v3 q8_0 model into
  `<UserCacheDir>/vito/local-stt/`, verifies both against hashes pinned in
  `localstt.go`, and runs it as a subprocess on a free localhost port. The
  daemon rewrites the provider to `openai` with that port (`resolveSTT`), so
  the transcription code has one path. Bumping the release means re-pinning
  every asset digest (GitHub's release API carries them) and the model's LFS
  sha256. A warm-up request runs before the engine counts as `running`: on a
  Vulkan build the first request compiles shaders and takes ~30 s. Language is
  detected by the model, uploads must be WAV.
- **While you speak**: an endpoint on this computer (loopback URL: Vito local
  once resolved, an own whisper-server) is sent the recording piece by piece
  (`internal/stt/local_stream.go`, Whistle's stream with a request as its
  engine): cut at pauses of 450 ms after at least 6 s, so after the stop only
  the last piece is left — 0.2–0.4 s on this CPU instead of 3–4 s for 30 s of
  speech (measured). The open piece is sent again for the live text
  (`stt.LiveText`; `HasPartials` stays false, so speech activity still comes
  from the level). Pieces join with `joinPieces`; a failed piece makes Finish
  send the whole recording. A remote endpoint still gets one request: it bills
  per request. Only while the AI cleanup is on (`stt.Pieces`, `config.STT.Whole`):
  the pieces' seams ("als... De tekst") are left for it to smooth; without
  it the recording goes whole, without live text.
- **Bring-your-own endpoint** (`stt.provider = "openai"`): whisper-server,
  Speaches, LocalAI, Groq, OpenAI. For whisper.cpp Vito sends `audio_ctx` sized
  to the recording (halves CPU time — Whisper always encodes 30 s otherwise),
  falls back to `/inference` on a 404, and joins whisper.cpp's newline-separated
  segments back into one line.

Measured on this machine (i9-10920X, 12 threads): Parakeet ≈ 1 s per dictation
on CPU, 0.25 s on Vulkan; Whisper large-v3-turbo ≈ 4–9 s on CPU, 0.4 s on CUDA.
Whisper is the better engine for Dutch with English jargon; Parakeet for CPU.
Benchmark only on an idle machine — a background encode inflated numbers 2×.

## Vito's own window

`vito window` shows the page in its own window: WebView2 through go-webview2 on
Windows (`cmd/vito/window_windows.go`, no cgo), GTK 4 + WebKitGTK 6.0 on Linux
(`cmd/vito/window_linux.go`, `internal/gtkwin`). `vito open` is what the tray, the island's logo,
the installer's "Vito" shortcut and a pinned taskbar button run: the window
unless `ui.window` is false (nil = on) or WebView2 is missing, else the web app
or a browser tab (`webapp.Native`/`ErrNoNative`). One window per user (mutex
`Local\VitoWindow`, URL handed over by WM_COPYDATA). go-webview2's `init()`
puts the main thread in a COM STA in every process; `undoEdgeInit` reverses it
for everything but `window` — without that the hotkey's recording never ended.
The window carries Vito's AppUserModelID (`notify.AppUserModelID`, also on the
installer's shortcut, so toasts say "Vito") and a relaunch command `vito open`.
When the daemon goes away under it (restart, `vito quit` from an update) the
window writes `<UserConfigDir>/vito/window-reopen` and the next daemon reopens
it within 5 minutes; the tray's Quit closes the window first, so it stays shut.
The window has no title bar of Windows' (`ncCalcSize`): the page runs to the
top edge and draws the caption buttons (`.winbar`, `winFrame` in
`web/index.html`, under `html.own-frame`); dragging, the top edge, the double
click and the system menu come back as `vitoWin` messages (`frameAction`),
because the WebView takes every mouse event in its area. No snap layouts on
hovering maximise (that needs the window's own hit test). The installed web app
does the same through Window Controls Overlay (`html.wco`, `display_override`
in the manifest). Sticky bars stop under the strip via `--sticky-top`/`--frame-h`.

On Linux `internal/gtkwin` **dlopens** GTK 4, JavaScriptCore and WebKitGTK 6.0
and looks every function up by name (`gtkwin.c`, no headers, the enums written
out and checked against the libraries' GTypes), so the binary still links
against libc alone — keep it that way; linking WebKitGTK would break the
AppImage's compatibility contract. Where the libraries are missing (an older
distribution, the Flatpak's freedesktop runtime) `vito window --probe` fails,
`windowSupported` is false and everything opens the web app or a tab, as on
Windows without WebView2. The daemon asks the probe in a child, once, and never
loads GTK itself; `/api/linux-tools` reports it as `window`, which shows the
`ui.window` toggle. GTK and JSC install signal handlers without `SA_ONSTACK`,
which Go needs: `vw_fix_signals` adds it (as Wails does) — after GTK starts,
after the WebView exists and at the first message.
One window per user and port: a Unix socket `$XDG_RUNTIME_DIR/vito-window-<port>.sock`
takes `nav` (URL plus the launch's XDG activation token) and `close`; a flock
beside it keeps two starting windows from both opening. Without a token
Wayland keeps the focus where it is, so niri and Hyprland are asked over IPC
(`focusOwnWindow`, by pid). The window never has GTK's title bar (an empty
titlebar widget; GTK keeps the frame and resize borders): on a tiling desktop
(`tilingDesktop`: niri, Hyprland, sway, …) none at all, as other windows there;
elsewhere the page draws it (`html.frame-gtk`), with the buttons, order and side
of GTK's `gtk-decoration-layout` (GNOME's default `appmenu:close` shows only
close). There a floating window gets the strip back, with maximise and close only
(`html.frame-float`, `cmd/vito/float_linux.go`): any tiling compositor marks the
windows it lays out with xdg-shell's tiled states and floating ones not
(`gtkwin.Tiled`, followed through the surface's `state`); niri marks every
window tiled under `prefer-no-csd`, so there its event stream decides (by pid).
`VITO_WINDOW_FRAME=own|bare` overrides for trying. Dragging, resizing
and the window menu start from the last button press, kept by a capture-phase
event controller. Wayland gives no say in placement, so only the size and
maximised state are kept (`window-gtk.json`). Downloads go to the Downloads
folder, with a notification. On niri with `prefer-no-csd` every window is
"tiled", so GTK draws no corners or shadow there (niri's own
`geometry-corner-radius` applies). Page pointers (Vito's cursor) come from
WebKit drawn at the widget's integer scale (2 on a 1.5× screen) and GTK shows a
texture cursor at its size in logical pixels — twice too large; `on_cursor`
swaps each for a callback cursor (GTK 4.16) that names the logical size, which
keeps it sharp too. Before 4.16 the page draws them 32/scale instead
(`__VITO_SHRINK_CURSORS__`, right size but soft). The launcher's icon follows `ui.accent`/`ui.radius`
(`cmd/vito/launchericon_linux.go`): the daemon draws it with `tray.BrandPNG`,
names it after its picture's hash and writes that file's **full path** into
`vito.desktop`'s `Icon=` (a new theme name left GNOME Shell showing a generic
icon until it rescanned). A desktop theme (`dms`, `omarchy`) draws the side
in use, primary into a deep primary as the page does, and is redrawn on the
desktop's light/dark switch (`pill.OnColorScheme`, the portal signal the
pill follows; the tray too). When an AppImage manager (DMS's Software Depot,
Gear Lever) has its own entry starting the same file, Vito's `vito.desktop`
gets `NoDisplay=true` (else Vito is listed twice) and the manager's `Icon=` is
pointed at the themed icon, its own kept as `X-Vito-Icon-Orig=` for the
default look. Measured in the VMs: KDE's taskbar follows at once;
GNOME's dock keeps a running app's icon and shows the new one from the window's
next start. On GNOME (`appmenu:close`) the strip shows only close; on KDE
minimise, maximise and close. Without WebKitGTK (the KDE VM before
`dnf install webkitgtk6.0`) `vito open` falls back to the browser. The PostToolUse hook restarts only the
`serve` process; the window closes with it and the new daemon reopens it.

## Vito updates itself

`internal/update.Auto` (setting `update.auto`, nil = on, only while the check is
on) downloads a newer release in the background, verifies it against the
`<asset>.sha256` published beside it, and installs it once the daemon has been
idle for 3 minutes: Windows runs the setup silently (only for a copy with
`unins*.exe` beside it; `[Run]` restarts Vito), Linux swaps `$APPIMAGE` and
re-execs, macOS replaces the `.app` from the `.dmg` and `open -n`s it. Flatpak,
distro packages and `dev` builds are left alone. The replaced version is noted
in `<UserConfigDir>/vito/updated-from` and reported once as `updated_from` in
`/api/update`. Keep the asset names (`Vito-Setup-<v>.exe`,
`Vito-<v>-<arch>.AppImage`, `Vito-<v>.dmg`, each with `.sha256`) stable — the
updater looks them up by name. The check (`update.Checker`) also uses those
names to decide what counts as an update: it lists the recent releases and
takes the newest one carrying this system's download (`PlatformAsset`), so a
release with only a Windows setup is no news on a Mac or Linux.

## Releases on GitHub

`.github/workflows/release.yml` builds all three downloads on GitHub's runners
when a `v*` tag is pushed — Windows (`build-installer.ps1`), Linux
(`build-appimage.sh` in `golang:1.26-bookworm`) and macOS (`build-macos.sh`) —
and puts them with their `.sha256` in a **draft** release "Vito <version>",
the checksums filled into the notes. Write the story at the top, then publish.
If a release for the tag already exists, its files are replaced and only its
checksum lines are touched. It can also be started by hand (Actions → Release)
with a version, with or without filling the release.

A release is for all three systems unless its annotated tag says otherwise
in a line of its message — `git tag -a v2026.12 -m "Vito 2026.12" -m
"Platforms: windows"` — or a run by hand names them (`platforms` input);
`scripts/release-platforms.sh` reads both. Only those are built, attached
and listed in the notes, the Flatpak follows only with linux, and the
updater announces the release only where it carries that system's download. The Flatpak follows from
`flatpak.yml`; the signed interface bundle stays a manual `publish-ui.ps1`,
because its key must not live in the repository's secrets.

The local scripts below remain the same builds, for testing or when CI is down.

## Releases (Windows)

Versions are calendar-based: `year.month`, plus a counter for further releases
in the same month — `2026.7`, then `2026.7.1`, `2026.7.2`, then `2026.8`. The
number is stamped into the binary at link time (`-X main.version=…`), so `vito
version`, the About page and the installer can never disagree.

```sh
pwsh -File packaging/build-installer.ps1            # next free number this month
pwsh -File packaging/build-installer.ps1 -Version 2026.7.2 -Tag
```

That produces `dist/Vito-Setup-<version>.exe` and a `.sha256` beside it. One-time
tooling, both installable without admin:
`winget install --id BrechtSanders.WinLibs.POSIX.UCRT` (mingw-w64, needed for
cgo) and `winget install --id JRSoftware.InnoSetup`.

The installer is per-user (no UAC), silent-capable
(`/VERYSILENT /SUPPRESSMSGBOXES /NORESTART`), and asks a running Vito to `quit`
before replacing its files. `packaging/vito.ico` is generated from the app icon
with `go run ./packaging/mkicon`; `cmd/vito/rsrc_windows.syso` embeds that icon
**and** the exe's VERSIONINFO (CompanyName/ProductName/FileVersion…, from
`packaging/versioninfo.json`) — proper metadata makes an unsigned binary trip
antivirus ML heuristics (Wacatac!ml) less. `build-installer.ps1` regenerates the
`.syso` with the exact release version on every build; to refresh the committed
one by hand:
`go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1 -64 -o cmd/vito/rsrc_windows.syso -icon packaging/vito.ico packaging/versioninfo.json`.
The build is not code-signed yet; when a certificate is available, wire
`signtool` into `build-installer.ps1` (that is the real fix for AV false
positives — metadata only softens the heuristic).

## Code signing (SignPath Foundation)

Vito is preparing for SignPath Foundation's free certificate (terms:
signpath.org/terms). What that asks of the code, all in place:

- **Metadata.** Every signed file carries product name `Vito` and the release
  number as product version — `vito.exe` from `packaging/versioninfo.json`
  (stamped by `build-installer.ps1`), the setup and its uninstaller from the
  `VersionInfo*` lines in `vito.iss`. Keep the two in step; SignPath enforces
  them. Copyright `Copyright (c) 2026 Vincent Blok`, as in `LICENSE`, also in
  the macOS `Info.plist`.
- **Privacy and system changes shown during installation**: the setup's page
  after the folder page (`PrivacyCaption/Desc/Text` in `vito.iss`, one per
  installer language). Change it when Vito starts contacting anything new by
  itself or changes something new on the system — and the privacy page on
  vito.talk with it.
- **No system change the user did not choose**: an installed copy leaves
  start-at-sign-in to the setup's checkbox (`installedBySetup` in `main.go`);
  the uninstaller removes the `vito://` key (`[Registry]`).
- **Uninstall instructions** in the README; **"Code signing policy"** section
  there too (team roles, privacy), linked from every release's notes.

Not done yet, because it needs the accepted SignPath project: wiring the
signing request into `release.yml` (sign `vito.exe` before the setup is
compiled, then the setup; the uninstaller needs Inno's `SignTool`).

The AppStream metainfo (AppImage and Flatpak) carries each release's notes:
after publishing a release, run `python scripts/metainfo-releases.py` and
commit; `stamp-metainfo.sh` adds the release being built, linked to its notes.

## Releases (Linux)

```sh
pwsh -File packaging/build-appimage.ps1 -Version 2026.7   # from Windows, via Docker
bash packaging/build-appimage.sh 2026.7                    # from Linux
```

The container is not a convenience, it is the compatibility contract: cgo links
against glibc and glibc is only forwards compatible, so the build image decides
the oldest system the result runs on. `golang:1.26-bookworm` puts the floor at
glibc 2.34 — Ubuntu 22.04, Debian 12, Fedora 35 and newer. Lower it by building
on an older image; raise it by accident and older distributions stop working.

The version is recorded where Linux tools look for it, not only in the file
name (which is gone once a user renames the file to `Vito.AppImage`):
`X-AppImage-Version` in the embedded `.desktop` files (AppImageLauncher, Gear
Lever, appimaged), a `<release>` entry in the AppStream metainfo (software
centres, `flatpak info`; added at build time by `packaging/stamp-metainfo.sh`
for the AppImage *and* the Flatpak), and update information
(`gh-releases-zsync|vinceecniv|Vito|latest|Vito-*-x86_64.AppImage.zsync`, read
with `--appimage-updateinformation`) with a `.zsync` beside the image, which
the release workflow uploads. Only release versions get the last two; dev
builds keep the committed metainfo and carry no update information.

Nothing is bundled beyond the binary. miniaudio dlopens ALSA/PulseAudio at
runtime, so there is no link-time audio dependency (`ldd` shows only libc and
libm), and the external helpers are checked for by the settings page rather than
shipped — copies would save nobody the install.

There is also a **Flatpak**, published to a self-hosted repository on GitHub
Pages by `.github/workflows/flatpak.yml` on every `v*` tag. Pages must be set to
"GitHub Actions" as its source and its `github-pages` environment must allow
`v*` tags to deploy, or the workflow builds and then fails at publish. See
`docs/flatpak.md`.

**Both the hotkey and text delivery go through the XDG portals first**, which is
what removed the `ydotoold` + `/dev/uinput` setup for every Linux user, sandboxed
or not. Read `docs/linux-portals.md` before touching any of it — in particular
the rule that the portal frontend advertises interfaces its backend may not
implement, so only a real attempt tells you anything.

Injection tries, in order: **XTEST** in an X11 session (`internal/x11`), then the
**RemoteDesktop portal** (GNOME, KDE), then **wtype**, then **ydotool**, then
clipboard-only. `inject.ActiveBackend` reports
which one won, and the settings page shows it — with a fallback chain, "it works"
and "it works the way you think" are different claims.

The hotkey prefers the **GlobalShortcuts portal** (`internal/hotkey/hotkey_linux.go`).
The portal refuses callers it cannot identify, so `cmd/vito/scope_linux.go`
re-executes Vito inside a systemd app scope when it is not already in one; it
fails open. The **signals stay supported permanently** as the fallback and the
documented route for scripts: `pkill -USR2 -f 'vito serve'` toggles a dictation
and `pkill -USR1 -f 'vito serve'` cancels it (`cmd/vito/signals_unix.go`). They
need no stable binary path and never mount a squashfs, so they are identical for
a Flatpak, an AppImage, a distro package or a plain binary. The per-desktop
commands are shown in the app under Settings → Activation
(`linuxActivationHTML` in `web/index.html`).

A compositor that reports press and release can send `pkill -RTMIN+1` and
`-RTMIN+2` instead: key down and up, read by `hotkey.Gesture` as hold to dictate,
double-tap for hands-free, and a lone tap dropped with a hint. That is how Caps
Lock works on niri. A bind on `Caps_Lock` itself is not enough, because niri
updates its XKB state before it looks for binds, so capitals lock anyway. Use
`caps:menu` in the xkb options and bind `Menu` (measured in a nested niri).
Press/release binds came after niri 26.04 (measured in a nested niri-git); 26.04
rejects them ("only one action is allowed per keybind"), so `SetNiriCaps` then
writes a plain `Menu` bind sending `-USR2` (start/stop, no hold) and
`NiriCapsStatus` reports `mode: "toggle"`.
Settings → Activation can write both into the user's `config.kdl` after
asking (`internal/hotkey/niri_caps_linux.go`): into the existing `binds`
block (niri allows one per file) between `// Vito: Caps Lock` and
`// Vito: end`, a dated `.bak` beside it, and `niri validate` on a copy in the
same folder (so includes resolve) before anything is replaced.
The Activation tab opens with "Your dictation key" (`dictKeyHTML`): the key in
use and the one-key option per system; own combinations stay below it.

Two portal paths cannot be tested on a compositor that lacks a backend — niri is
the canary here, and it has neither. Each has a manual test behind an environment
variable, to be run on GNOME or KDE:

```sh
VITO_PORTAL_TEST=1 go test ./internal/inject/ -run TestPortalSession -v
VITO_GS_TEST=1     go test ./internal/hotkey/ -run TestGlobalShortcutsSession -v
```

Opening Vito's page (tray, island, first run) goes through `internal/webapp`:
an installed Chromium-family web app is started instead of a browser tab. Its
id comes from the browser's web-app sync store (`<profile>/Sync Data/LevelDB`,
`web_apps-dt-<id>` followed by the start URL), because the id alone does not
say which page it is; the launcher is found by that id — a desktop entry's
`--app-id` on Linux, a Start menu `.lnk` (arguments in UTF-16) on Windows, an
app shim's `CrAppModeShortcutID` in `~/Applications/*/` on macOS. Only the
Linux path has met a real browser (Brave); the others are tested on fakes.

Where a stable path *is* baked in — the XDG autostart entry and the `vito://` URL
handler that relaunches the daemon for the PWA — use `internal/selfexe`, which
prefers `$APPIMAGE` over `os.Executable()`; the latter points into the throwaway
`/tmp/.mount_*` squashfs and would break after a reboot.

The **dictation pill** (`internal/pill`) floats while dictating: `render.go` draws
it without any platform code, `window_linux.go` is a small hand-written Wayland
client for a wlr-layer-shell surface, connected only while the pill shows. It
must never take the keyboard focus, or it would swallow the paste it announces.
`ui.pill_style` picks how it shows the voice: the glow (default, ""), `bars`, or `vito`,
the mascot redrawn in Go (`mascot.go`, in the SVG's own coordinates — keep it in
step with `mascotSVG` in `web/index.html`).
The live transcript's speech glow (`trGlowPaint` in `web/index.html`, on or
off in that card's menu) is `drawGlow` ported to a canvas — keep the two in step.
Only the pill takes the pointer (an input region, `inputBox`): hovering shows ✕
(cancel) and ✓ (stop), a click on the resting pill starts hands-free on that
screen. Every object id in `window_linux.go` is taken in order, an unused one by
a sync, so the ids handed out later (`newID`, for `setInput`) leave no gap.
The pill also opens into a card (`card.go`, `notes.go`) for a failed dictation
and for a new achievement, which the server announces after each dictation
(`recordAchievements` → `Daemon.Announce`). An achievement's card has a turning
gradient edge (`spinRing`); a click on it opens Vito on the achievements tab
(a `show` event; with no page open the server hub keeps it for the page that
connects next, `keptFor`). Text is drawn with Sora from
`internal/pill/font` (OFL) through `golang.org/x/image`; its words come from
`internal/uitext`, the tray's translation tables, so they belong in TR.nl too.
Pointing at a resting pill for a moment, or right-clicking it, opens the island
(`island.go`): its own window per screen (`openIslandWindow`, lower margin) with
the last dictation to paste again, today's words and saved typing time
(`pill.Sources`, fed from history in `main.go`), the logo that opens Vito, and behind ☰ the quick settings, with
the cleanup rule sets as a list of their own. The pin in its header keeps it open as a window
(`ui.island_pin`): dragged by its free space (an unpinned one pins itself once dragged), the resting pills give way to it
and a dictation draws into it (`embedWindow`, laid where the microphone is).
Two niri findings shaped the drag, both measured in a nested niri: during a
button-held drag niri reports pointer positions from where the surface was when
the button went down, and a layer surface anchored left and right with a fixed
width sits against the left edge instead of centred. So the drag prefers
`zwp_relative_pointer_v1` motion, falls back to start position plus the whole
way since the press, and places the window from the left edge with the screen
width from niri's `Outputs` (`screenSize`), which also keeps it on screen. `ui.pill_live` shows the partial
transcript in a strip over the pill. A lone tap of the dictation key ends in a
card instead of a desktop notification once a pill window has opened
(`Daemon.SetHintShown`). After each dictation the pill asks the desktop whether
a window had the keyboard (`focusSource.window`, niri's `FocusedWindow`); when
none had, a card offers the text for the clipboard. AT-SPI could tell an
editable field from the rest, but on niri the accessibility bus is off, so
browsers and terminals never register there — it was measured, not assumed.
A cancelled dictation keeps its recording for 5 minutes (`internal/daemon/kept.go`,
not transcribed, not in the history; a new dictation or quitting deletes it):
the pill shows a card and the island's last-dictation box offers it, and
`RestoreCancelled` transcribes the file and pastes it like any dictation.
The resting pill (`ui.pill_idle`, on unless set to false,
`idle.go`) is one still window per screen on the Top layer, on its own connection;
a dictation's window opens over it on the Overlay layer. Light or dark follows
`ui.theme`, then the Settings portal's `color-scheme`, live. On niri the resting
pill of the focused screen stands out and the others dim (`focus_niri.go`, the
IPC event stream: layer-shell cannot tell). Another window manager adds a
`focusSource`, another OS a `window_*.go`: the seams are listed in `pill.go`. Try
the window with
`VITO_PILL_TEST=1 go test ./internal/pill/ -run TestWindow -v`.

### The pill on other desktops

All measured in VMs (`~/VMs/linux` on the development machine: `mk.sh` makes a
Fedora 45 or Ubuntu desktop VM from the cloud image, `mk-mint.sh` installs
Linux Mint from its ISO, `run.sh` boots one with ssh, VNC, QMP and the private
`vmmic` microphone; the Windows VM is the research one).

- **Windows** (`window_windows.go`): a layered, topmost, never-activated window
  per picture, on its own locked thread with per-monitor DPI awareness for that
  thread only. The 2× picture is scaled to the screen's DPI (`resample.go`).
  Click-through except over the input box, which a 16 ms timer watches.
  `focus_windows.go`: the screen of the foreground window; `theme_windows.go`:
  `AppsUseLightTheme`. Caps Lock is `hotkey_windows: "capslock"`, read by the
  existing low-level hook and swallowed, so capitals never lock. Capitals
  locked while no hook ran (Vito restarting mid-press) are unlocked when the
  hook starts and at the next press, with a Caps Lock press tagged
  `capsMark` that the hook lets through (`capsOff`).
- **KDE** and **Hyprland** have layer-shell: the Linux window works as is.
  KDE's screen size comes from `kscreen-doctor -j` (`focus_kde.go`; without it a
  dragged island leaves the screen and KWin closes it, "invalid geometry");
  Hyprland's from its IPC (`focus_hyprland.go`). A placed island is anchored at
  the bottom, so it stays clear of a taskbar.
- **GNOME** (51 at the time) has none, so Vito installs its own Shell extension
  (`gnome/extension.js`, embedded, written to the user's extension folder by
  `gnomeext.go` and enabled). Vito sends it the pictures over D-Bus
  (`talk.vito.Pill`, `window_gnome.go`); it shows them as chrome, which never
  takes the keyboard. GNOME loads a new or updated extension only at the next
  login; `/api/linux-tools` reports `gnome_ext` and the settings page says so.
  Bump `version` in `metadata.json` (and `VERSION` in the script) with every
  change, or users keep the old one. GNOME 51 dropped `affectsInputRegion` and
  `global.display.set_cursor`; the script tries both the old and the new way.
- **Caps Lock on Linux** reaches the desktop as Menu (XKB `caps:menu`,
  `hotkey.CapsAsMenu`): GNOME takes it live (gsettings), KDE only after a new
  login (kxkbrc; neither its reload signal nor `--notify` applied it), Hyprland
  at runtime with binds that signal Vito (`hyprctl eval` Lua from 0.55, keywords
  before). KDE and GNOME then bind Menu through the GlobalShortcuts portal,
  whose Activated/Deactivated feed `Gesture`. On KDE Menu is also the standard
  "open context menu" key, which its dialog warns about.
- **X11** (Linux Mint's Cinnamon, still X11 by default in 22.3; any X session):
  `internal/x11` does what the portals do on Wayland, with no helper tools —
  a key grab on the root window for the hotkey (press and release, auto-repeat
  pairs dropped, re-grabbed on a keymap change; Vito owns the keys as on
  Windows, so the settings page shows the capture fields), XTEST for the
  keystrokes (`backendX11`), and the clipboard as a selection Vito serves
  itself. The pill (`window_x11.go`) is an override-redirect ARGB window whose
  SHAPE input region is the input box; placed by Vito in the screen's work
  area (`_GTK_WORKAREAS_D0`, else `_NET_WORKAREA`), scaled by `Xft.dpi`.
  xgb's extension `Init` writes package maps every connection reads, so the
  first `x11.Open` readies RANDR/SHAPE/XTEST once and later connections only
  take the opcodes (`Conn.Ext`) — calling `Init` per connection crashed Vito.
  Caps Lock: `caps:menu` in `org.cinnamon.desktop.input-sources` (Cinnamon 6.4+;
  libgnomekbd before; `setxkbmap` elsewhere), applied live, then Menu is grabbed.
- **Ubuntu 26.04** (GNOME 50.1): pill (extension), portal hotkey and pasting
  work. Caps Lock did not: with `caps:menu` set, the GlobalShortcuts binding on
  Menu fired for the real Menu key but never for Caps Lock (Fedora's GNOME 51
  fired for both). Cause not found; F-keys and combinations work.
- **macOS** (`window_darwin.go`/`.m`, written without a Mac, so untested): a
  borderless non-activating `NSPanel` per picture that never becomes key, on
  every Space and over full screen apps (the resting pill one level lower), the
  2× picture as its layer's contents. Click-through except over the input box,
  watched by a 16 ms timer as on Windows. AppKit needs the main thread, which
  is the tray's `NSApplication`: with the tray off there is no pill. The screen
  in use is the frontmost app's window (`CGWindowListCopyWindowInfo`, which
  needs no Screen Recording right for bounds). The dictation key defaults to
  **Fn** (`hotkey_windows: "fn"`), as in Wispr Flow: hold to dictate, double-tap
  or Fn+Space for hands-free, and Fn with any other key cancels the dictation
  it began and lets the key through (`Gesture.HandsFree`/`Abort`). Fn arrives
  as a flags-changed event and is never swallowed, so macOS still acts on 🌐
  unless “Press 🌐 key to” is “Do Nothing” — the settings page says so. CI's
  `macos-latest` job (on a pull request) is the only compile check.
- In the Hyprland VM a release was lost when QEMU's `send-key` and
  `input-send-event` were mixed; with `input-send-event` alone it never was.
  Drive keys in these VMs with one of the two.

The settings page offers the pill's options where `pill.Available()` says it
works. The PWA's detached (Picture-in-Picture) window was removed in its
favour; it is in the git history.

## Releases (macOS)

```sh
bash packaging/build-macos.sh 2026.8    # -> dist/Vito-2026.8.dmg (+ .sha256)
bash packaging/build-macos.sh 2026.8 --release   # also attach it to release v2026.8
```

Must run on macOS; only the Xcode Command Line Tools are needed. The script
builds both architectures and merges them with `lipo`, so one download is
native on Apple Silicon and Intel.

`--release` uploads the `.dmg` and `.sha256` to the existing GitHub release
(normally the draft the Windows build made, with the Mac checksum still a
placeholder such as `MAC_DMG_SHA256`) and writes the real hash into the
"Checksums" block of its notes. Always use it for a release; publishing the
draft stays a separate, deliberate step.

No Mac at hand: the release workflow (see "Releases on GitHub") builds the dmg
on a GitHub macOS runner. A VM is not an option: macOS may only be virtualised
on Apple hardware.

Two `Info.plist` keys carry the behaviour the binary cannot have on its own:
`NSMicrophoneUsageDescription` (without it macOS denies the microphone outright
instead of asking, and dictation records silence) and `LSUIElement` (keeps Vito
out of the Dock — it lives in the menu bar).

The DMG opens as a styled installer window — app on the left, Applications on
the right, arrow between them. That layout is not a property of the image but
of the volume's `.DS_Store`, so the build mounts a read-write image, has Finder
arrange it (`packaging/dmg-layout.applescript`), and only then compresses it.
The artwork comes from `go run ./packaging/mkdmgbg`, alongside `mkicon`.

Two ordering traps live in that step, both already worked around:
`hdiutil create -srcfolder` silently drops a staged `.VolumeIcon.icns`, and
applying the window settings makes Finder rewrite the volume's Finder info —
which deletes that file and clears its custom-icon flag. So the volume icon is
written *after* the Finder step, directly onto the mounted image. Moving it
earlier looks tidier and silently loses the icon.

The build is signed with a **self-signed certificate**, created once per machine
by `packaging/make-signing-cert.sh` and picked up automatically; without it the
build falls back to ad-hoc and says so. The certificate is not a Developer ID
and changes nothing about Gatekeeper. What it changes is what the permissions
macOS stores are tied to:

    ad-hoc     designated => cdhash H"…"
    this cert  designated => identifier "io.github.vinceecniv.vito"
                             and certificate root = H"…"

The ad-hoc form names one exact binary, so every rebuild silently invalidated
the user's Accessibility grant. The certificate form survives it — verified by
granting the permission, rebuilding under a new version number, reinstalling,
and finding the hotkey still registered without re-granting. Sign every release
with the same certificate or that guarantee is gone.

If a build asks for the keychain password — twice, once per architecture slice
of the universal binary — the key's **partition list** is the reason.
`security import -T /usr/bin/codesign` only sets the access list, and macOS
gates on both. `make-signing-cert.sh` fixes it, asking for the login keychain
password because `security set-key-partition-list` cannot be run without it.
Re-run the script any time; it repeats that step even when the certificate
already exists.

Gatekeeper is untouched by this: `spctl -a` still rejects the app, the first
launch still needs Open Anyway, and Finder still draws a ⌛ after "Vito".

Do not go hunting for that badge in the packaging; it was measured. A notarised
app placed in the same disk image gets no badge and Vito does; the badge follows
the app when copied out to a local disk, so it is not about the image; and it is
unaffected by `com.apple.quarantine`, present or removed — so approving the app
(right-click → Open) does not clear it either. Only notarisation does. Note it
only shows in Finder's *icon* view, which makes column view a misleading place
to check. A Developer ID certificate plus
`notarytool` fixes both at once; nothing in the code can.

Two permissions gate the platform code, and they fail differently:

- **Microphone** — asked for automatically the first time Vito records.
- **Accessibility, when the toggle is on but Vito still says denied** — the
  stored approval is a *code signing requirement*, and for an ad-hoc signature
  that requirement is the exact cdhash, which changes with every build. The
  switch stays on while pointing at a binary that no longer exists, and running
  the same app from a second path (a mounted DMG, the build tree) adds its own
  entry. Restarting does not help; clearing it does:

  ```sh
  tccutil reset Accessibility io.github.vinceecniv.vito
  ```

  Then let Vito ask again (Settings → Activation → Grant Accessibility
  permission) so the approval attaches to the copy actually running.

- **Accessibility** — never asked for automatically. It gates both the
  CGEventTap in `internal/hotkey` (no hotkey without it) and CGEventPost in
  `internal/inject` (paste and type modes; clipboard-only still works). The
  hotkey status reports `ErrCode: "denied"` so the settings page can explain
  it. `inject.RequestAccessibility()` triggers the system prompt, but macOS
  shows it once per app per login — spend it on a user action, not a startup
  check.

`cmd/vito/launch_darwin.go` is why double-clicking the app works at all: with no
arguments Vito prints its usage, which is useless for a bundle, so inside
`.app/Contents/MacOS/` the default command becomes `serve`.

The two remaining backends are deliberately unalike. `internal/audio/level_darwin`
is cgo against the CoreAudio HAL, because there is no shell tool that reads a
specific capture device's volume. `internal/media/media_darwin` shells out to
`osascript` instead, mirroring how the Linux backend uses pactl/playerctl —
macOS has no public per-app volume, so duck lowers the one system slider, and
pause drives only the scriptable players. Never talk to a player without
checking `is running` first: telling a stopped app to pause *launches* it.

## Language

The user writes in Dutch and the UI's source strings are Dutch. Answer in Dutch.
