<p align="center">
  <img src="assets/marketing/banner.png" alt="Vito — Voice In, Text Out" width="100%">
</p>

<p align="center">
  <b>Hold a key. Speak. Clean text lands at your cursor — in any app.</b><br>
  A free, open-source, cross-platform voice-dictation tool. You bring your own API key; there's no subscription.
</p>

<p align="center">
  <a href="https://vito.talk/app"><img alt="Try it in your browser" src="https://img.shields.io/badge/Try%20it-in%20your%20browser-FF6B5E?style=for-the-badge"></a>
  <a href="#download"><img alt="Download" src="https://img.shields.io/badge/Download-Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-7C3AED?style=for-the-badge"></a>
  <a href="https://vito.talk"><img alt="Website" src="https://img.shields.io/badge/Website-vito.talk-2B2440?style=for-the-badge"></a>
  <a href="https://ko-fi.com/vito_app"><img alt="Ko-fi" src="https://img.shields.io/badge/Support-Ko--fi-FF6B5E?style=for-the-badge"></a>
</p>

<p align="center">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-2B2440">
  <img alt="Languages" src="https://img.shields.io/badge/languages-60-7C3AED">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-FF6B5E">
  <img alt="Pricing" src="https://img.shields.io/badge/pricing-free%20%C2%B7%20bring%20your%20own%20key-2B2440">
  <img alt="Offline" src="https://img.shields.io/badge/offline-local%20engine%20included-7C3AED">
</p>

---

## What is Vito?

**Vito** is short for **Voice In, Text Out**. It's a small background app that turns your voice into
polished, ready-to-use text — anywhere you can type. It comes with a friendly, built-in web interface to
manage everything — settings, history, dictionary and more — shown just below.

<p align="center">
  <img src="assets/marketing/vito-demo.gif" alt="Vito in action — speak and clean text is pasted at your cursor" width="480">
</p>

You hold your dictation key — **Caps Lock** on its own, **Fn** on a Mac, or a combination of your own — speak
naturally, and Vito:

1. **Transcribes** your speech with a best-in-class speech-to-text engine — cloud, or a
   [local one](#offline-if-you-want-it) that runs on your own machine, then
2. **Cleans it up** with AI — stripping the "uhm"s and false starts, fixing punctuation, building proper sentences, and
3. **Pastes** the finished text straight at your cursor — in your editor, your browser, Slack, an email, anywhere.

No window to switch to, no copy-paste dance. Talk, and the text appears where you're already working —
while a small [pill](#the-pill) at the bottom of the screen shows that Vito is listening.

> **Try it first, without installing anything:** open **[vito.talk/app](https://vito.talk/app)** and start
> dictating in your browser — no account, no key needed. [More below](#try-it-in-your-browser).

<p align="center">
  <img src="assets/marketing/flow.svg" alt="Press → Speak → Paste" width="100%">
</p>

---

## One key: Caps Lock (Fn on a Mac)

Dictation should be one key away, and the key nobody misses is **Caps Lock**. Make it Vito's dictation key
with one click under Settings → Activation:

- **Hold** it to dictate — let go and the text lands at your cursor.
- **Double-tap** it for hands-free — Vito keeps listening until you press it once more.
- **Tap** it by accident and nothing is recorded; Vito just shows how it works.

Capitals no longer lock, and Shift works as always. On a **Mac** the same key is **Fn (🌐)** — the default
there, with **Fn + Space** for hands-free. Prefer a combination? Any key or combination of
your own works everywhere, and the settings show which one is active.

<details>
<summary><b>How Caps Lock gets there on each system</b></summary>

<br>

- **Windows, macOS and X11** (Linux Mint, any X session): Vito reads the key itself.
- **GNOME and KDE:** Vito asks your desktop through the shortcuts portal; you confirm once (on KDE, after
  logging out and back in once).
- **Hyprland:** Vito sets it up by itself while it runs.
- **niri:** Vito offers to add the two lines to your `config.kdl` — it asks first, keeps a copy of the file,
  and lets niri check the change before anything is replaced.
- **Ubuntu 24.04** (GNOME 46) has no shortcuts portal yet, and on **Ubuntu 26.04** Caps Lock doesn't reach the
  binding; a function key or a combination works fine there.

</details>

---

## The pill

While you dictate, a small **pill** floats at the bottom of the screen, over any app, and follows your voice —
as a rolling **glow** (the default), as **bars**, or as **Vito** himself talking along. It never takes the
keyboard, so the text still goes where you were typing.

<p align="center">
  <img src="assets/marketing/vito-pill.png" alt="The pill in its three styles, the cancelled-dictation card, and the island with the last dictation and today's figures" width="100%">
</p>

- 💬 **Live text** — the words appear in the pill while you speak (with a streaming speech service).
- 🫧 **A resting pill** stays at the bottom between dictations: click it to start, or point at it to open the
  **island** — your last dictation to paste again or copy (the arrows beside it go back through the ones
  before), today's words and saved typing time, and quick settings. Pin the island and it stays open as a
  small window you can drag anywhere; while you dictate, the words run in it, the pill under it.
- ↩️ **Cancelled by mistake?** The recording is kept for five minutes on your computer — click the card to get
  the text after all. Nothing is transcribed or stored unless you do.
- 🪧 **Cards** for what matters: a failed dictation (with the audio kept), a new achievement, or text that had
  no window to go to — one click puts it on the clipboard.
- After **15 seconds** a small clock shows how long you've been talking.

The pill works on **Windows**, **macOS**, and on Linux with **GNOME** (through a small Shell extension Vito
installs itself — log out and back in once), **KDE**, **Hyprland**, **niri** and other wlroots compositors, and
**X11**.

---

## Try it in your browser

**[vito.talk/app](https://vito.talk/app)** is Vito without the install: the same interface, running entirely
in your browser.

- 🎙️ **Speech recognition in the browser** — **Whistle**, a small model (18 MB, downloaded once) that then
  works offline. Seven languages: English, Dutch, German, French, Spanish, Italian and Polish. Fine for
  trying Vito; for the best results add a **Soniox** key or any **OpenAI-compatible** endpoint (Groq, OpenAI)
  right in the settings.
- ✨ **AI cleanup and Vito Assist** with your own key (Groq, OpenAI, Anthropic), straight from the browser.
- 📋 **The text lands on your clipboard**, and a hotkey of your choice works while the tab has focus.
- 🔒 **Your dictations stay in your browser** — history, statistics, streaks, achievements and dictionary
  included. Nothing goes to a Vito server, because there isn't one.

What the browser can't do is reach into other programs: a hotkey that works everywhere, text typed straight
at your cursor, the larger speech models and sync between computers need the app. When you install it, the
browser version **finds it by itself** and **moves everything you dictated** over in one click — the app
shows what came in and asks before taking it. From then on the page simply opens the app.

> Vito is made for dictating at a computer. It runs on a phone or tablet too, but without a hotkey and
> only via the clipboard — your keyboard's own dictation button is usually handier there.

---

## Why Vito?

Dictation apps like [**Wispr Flow**](https://vito.talk/compare/wispr-flow/),
[**Superwhisper**](https://vito.talk/compare/superwhisper/),
[**Aqua Voice**](https://vito.talk/compare/aqua-voice/) and [**Willow**](https://vito.talk/compare/willow/)
are excellent — but most of them charge **a monthly subscription**, typically **€12–€30 a month**, whether
you use them a little or a lot. (Each name links to a side-by-side comparison on vito.talk.)

Vito flips that model:

| | Subscription apps | **Vito** |
|---|---|---|
| **Cost** | Fixed €12–€30 / month | **Only the API you actually use** |
| **Idle months** | You still pay | **You pay nothing** |
| **Your key** | Locked to their backend | **Bring Your Own Key — your accounts** |
| **Source** | Closed | **Open source (MIT)** |
| **Tracking** | Varies | **None. Zero telemetry.** |
| **Languages** | Varies | **60, UI translated into all 60** |
| **Offline** | Usually cloud-only | **Optional — a local engine, €0** |

> **The app itself is free.** You only pay the speech-to-text and AI providers directly, for exactly what you
> dictate. Stop using it for a month and that month costs you **€0** — no recurring charge, ever.

---

## What does it cost to run?

Vito uses a **Bring Your Own Key (BYOK)** model.

<details open>
<summary><b>New to "Bring Your Own Key"? Here's what it means.</b></summary>

<br>

Instead of paying Vito, you create your own free account with the AI providers Vito uses, generate a
personal **API key** (a secret password that lets software use the service on your behalf), and paste it
into Vito once. From then on, Vito talks to those services **directly, using your account**, and you're
billed by them — pay-as-you-go, usually fractions of a cent per use.

Nothing runs through a middle-man server. It's *your* key, *your* account, *your* data, *your* bill.

</details>

<br>

Cloud speech-to-text is billed **per hour of audio**. In practice that's about **15 cents (€0.15) for a solid hour
of continuous talking** — and almost nobody dictates non-stop.

| Your usage | Roughly costs |
|---|---|
| A busy hour of solid dictation | **~€0.15** |
| Normal daily use (email, notes, chat) | **a few euros / month** |
| **100 hours** of non-stop speech in one month | **~€15** |

To spend €15 in a month — a typical *monthly* subscription price elsewhere — you'd have to speak
**one hundred hours** without pausing. Even heavy, everyday users usually land at **just a few euros a month.**

> **Start free — no credit card.** Pair **[AssemblyAI](https://vito.talk/setup/assemblyai/)** (speech-to-text,
> free starting credit) with **[Groq](https://vito.talk/setup/groq/)** (AI cleanup, free tier) and you can set
> Vito up and start dictating without paying anything or entering a card.
>
> **Or skip the bill entirely** — run speech-to-text on your own machine with the built-in local engine below.

---

## Offline, if you want it

Vito comes with **two speech engines that run on your own computer**, installed from the settings with one
button. The small one is **Whistle** by Cactus Compute — an 18 MB download, seven languages (English, Dutch,
German, French, Spanish, Italian, Polish), with **live text while you speak**, cut at your pauses. The big one
is **Vito local** — *Install, ≈ 1 GB, once* — and with it the cloud becomes optional:

- 💸 **Free** — no key, no account, no per-hour bill.
- 🔒 **Private** — your audio never leaves the computer; there is nothing to send.
- ⚡ **Fast** — roughly a second per dictation on a desktop CPU, a quarter of that on a GPU.
- 🌍 **25 European languages**, detected automatically. The text arrives when you stop talking, not word by word.

Under the hood it's [parakeet.cpp](https://github.com/mudler/parakeet.cpp) running NVIDIA's
**Parakeet TDT 0.6B v3** — a pinned, checksum-verified build that Vito downloads, starts and stops for you.
It uses the GPU where there is one (Vulkan on Windows and Linux, Metal on Apple Silicon) and the CPU where
there isn't. Nothing to install by hand, no Python, no Docker.

> Already run your own server? Point Vito at **any OpenAI-compatible audio endpoint** instead —
> whisper.cpp's `whisper-server`, [Speaches](https://speaches.ai), [LocalAI](https://localai.io).
> Add a local cleanup model (Ollama, LM Studio) and Vito never touches the internet at all.

---

## AI cleanup — from spoken to polished

Raw speech-to-text gives you a literal transcript. Vito adds an **AI cleanup pass** that turns it into text
you'd actually send:

- **Removes fillers** — "uh", "uhm", "you know", "I mean…", repeated words and false starts.
- **Follows your corrections** — "at four, no wait, at five" comes out as *at five*.
- **Lays out lists and emails** — "first… second…" becomes a numbered list; a greeting and sign-off get their
  own lines; a spoken email or web address is written as one.
- **Fixes punctuation and capitalization**, and builds well-structured sentences.
- **Understands spoken commands** — say "new line" / "new paragraph" and it becomes real formatting.
- **Turns named emoji into emoji** — "thumbs up emoji" → 👍 — but only when you're clearly naming one.
- **Applies your dictionary** — names and jargon come out spelled the way you want.
- **Runs on the model you choose** — [Claude](https://www.anthropic.com), any **OpenAI-compatible** endpoint like [Groq](https://groq.com) (with a **free tier**), or a fully **local model** (Ollama, LM Studio) so the text never leaves your machine.

If cleanup ever errors or times out, Vito pastes the raw transcript instead — **a dictation is never lost.**
Both the raw and cleaned versions are kept in your history.

---

## Vito Assist — say "Vito, …" and it acts on your words

Beyond cleaning up, Vito can take a **spoken command**. Start a dictation with **"Vito, …"** and a short
instruction — it isn't typed out, it's carried out on your next dictation, or on the text already on your
clipboard:

- **Reshape** — *"Vito, translate to English"*, *"Vito, summarise this"*, *"Vito, turn this into bullet points"*.
- **Answer** — *"Vito, question"* then ask it, or *"Vito, reply to this"*.
- **Clipboard** — *"Vito, summarise the text on the clipboard"* — the result goes back to your clipboard, ready to paste.

It runs through the AI-cleanup pass, so it needs cleanup on — and you can point it at its own, heavier model
when you want. Usage gets its own statistics and achievements.

---

## 60 languages — speech *and* interface

Vito dictates in **60 languages**, and its entire interface is **translated into all 60** as well.

<details>
<summary><b>See all 60 languages</b></summary>

<br>

- **Western Europe (11):** English, Dutch, German, French, Spanish, Portuguese, Italian, Catalan, Galician, Basque, Welsh
- **Northern Europe / Baltic (7):** Danish, Swedish, Norwegian, Finnish, Estonian, Latvian, Lithuanian
- **Slavic (12):** Russian, Ukrainian, Belarusian, Polish, Czech, Slovak, Slovenian, Croatian, Serbian, Bosnian, Bulgarian, Macedonian
- **Rest of Europe / Turkic (7):** Greek, Romanian, Hungarian, Albanian, Turkish, Azerbaijani, Kazakh
- **Middle East (4):** Arabic, Hebrew, Persian, Urdu
- **South Asia (9):** Hindi, Bengali, Punjabi, Marathi, Gujarati, Tamil, Telugu, Kannada, Malayalam
- **East & Southeast Asia (8):** Chinese (Mandarin), Japanese, Korean, Vietnamese, Thai, Indonesian, Malay, Tagalog (Filipino)
- **Africa (2):** Swahili, Afrikaans

</details>

<br>

That's **nearly every language with more than 50 million speakers**: roughly 75–80% of the world natively,
and **90%+ of humanity** once you count second and lingua-franca languages.

---

## Privacy

- **No tracking. No telemetry. No analytics.** Vito never phones home.
- Your **history, statistics and settings stay on your own device** — in the
  [browser version](#try-it-in-your-browser), in your own browser.
- **Sync between computers goes through a folder you already sync** (Dropbox, OneDrive, Nextcloud, iCloud
  Drive, Syncthing…). Vito only reads and writes files there; your sync app moves them. No account, no
  Vito server, and settings and API keys never leave the computer they're on.
- The only thing that leaves your computer is the **audio you dictate**, sent **directly** to the
  speech-to-text provider, and — if cleanup is on — the **transcript**, sent directly to the AI provider.
  Nothing more, and only when you're actively dictating. Run cleanup on a **local model** and even the
  transcript never leaves your machine.
- Because it's **Bring Your Own Key**, that data flows through **your own accounts**, not ours. There is no
  Vito server in the middle.
- Choose the **local engine for speech and a local model for cleanup**, and nothing leaves the machine at
  all — Vito works with the network unplugged.

### Providers Vito uses

| Purpose | On your machine | In the cloud |
|---|---|---|
| **Speech-to-text** | **[Vito local](#offline-if-you-want-it)** or **Whistle** (no key needed) · any OpenAI-compatible endpoint: [whisper.cpp](https://github.com/ggml-org/whisper.cpp), [Speaches](https://speaches.ai), [LocalAI](https://localai.io) | [Soniox](https://soniox.com) · [AssemblyAI](https://www.assemblyai.com) · hosted Whisper at [Groq](https://groq.com) / [OpenAI](https://openai.com) |
| **AI cleanup** | A local model via [Ollama](https://ollama.com) or [LM Studio](https://lmstudio.ai) | [Anthropic](https://www.anthropic.com) (Claude) · [Groq](https://groq.com) (free tier) · [OpenAI](https://openai.com) |

Pick one per row. You need **at most one key to get started** — none at all with the local engine — and the
AI-cleanup key is optional, though it's what turns a transcript into finished text.

**Step-by-step setup guides**, one per provider:
[Soniox](https://vito.talk/setup/soniox/) · [AssemblyAI](https://vito.talk/setup/assemblyai/) ·
[Anthropic](https://vito.talk/setup/anthropic/) · [Groq](https://vito.talk/setup/groq/) (a free-tier option
for AI cleanup) — or browse [all setup guides on vito.talk](https://vito.talk/setup/).

---

## Features

Vito is **simple to use, but powerful under the hood.**

### Dictation & text
- ⌨️ **One key** — hold [Caps Lock (Fn on a Mac)](#one-key-caps-lock-fn-on-a-mac) to talk, double-tap for hands-free; or any combination of your own, tap to toggle or hold to talk.
- ✨ **AI cleanup** of every dictation (fillers, punctuation, new lines, spoken emoji).
- 🪄 **[Vito Assist](https://vito.talk)** — say "Vito, …" with a command to translate, summarise, answer or reshape your dictation (or your clipboard), instead of typing it out.
- ⏸️ **Auto-stop on pause** — Vito can stop by itself when you stop speaking.
- 📋 **Paste, type or clipboard-only** injection modes for maximum app compatibility.
- 📝 **Text snippets** — say *"my sign-off"* or *"my meeting link"* and Vito types the fixed text you set,
  untouched by the AI cleanup.
- ↩️ **Undo a cancel** — a cancelled dictation can be restored for five minutes.
- 🔒 **Offline speech recognition** — a local engine Vito installs for you: free, private, no account.
- 📁 **Upload an audio file** to have it transcribed to text.

### Dashboard
- 📊 **A dashboard you arrange yourself** — drag cards around like icons on a phone, make each one, two or three cells wide, hide what you don't need. Your layout is kept with your settings, so it survives a new browser and goes along with a backup.
- 📅 **Any period** — today, the last weeks or months, all time, or any from–to range in a calendar — with the change against the period before (*▲ 12%*).
- 📈 **Statistics that say something** — words dictated with sentences, activations, spoken and saved time; your speaking rate; how often AI cleanup changed your text; the languages you dictate in; a word cloud of what you talk about; a 26-week calendar; and costs with where the month is heading.
- 🔥 **A streak to keep alive** — two days off in any seven are forgiven, so a weekend never breaks it — with a celebration when you beat your record.
- 🎭 **Meet Vito** — the logo with a face, who chats along while you dictate, reacts to what happens, gets up to tricks in between and falls asleep when you leave him alone.

### Interface
- 🌗 **Light & dark mode**, switching automatically with your OS preference.
- 🌍 **UI translated into 60 languages.**
- 💊 **[The pill](#the-pill)** — Vito on screen while you dictate, over any app, with live text; and a resting
  pill that opens into a small panel with your last dictation and quick settings.

- 🧪 **Built-in demo mode** with sample content, so a fresh install has something to show.

### Organize & improve
- 🔎 **Searchable history** of everything you've dictated.
- 📖 **Dictionary** for names, jargon and common mishearings — corrected automatically.
- 🔊 **Play back and save** your recordings.
- 🏆 **Achievements & gamification** to track milestones.

### System & maintenance
- 🚀 **Start with your computer**, so Vito is always ready.
- 🔄 **Sync between your computers** through a folder your sync app already keeps the same — dictations,
  statistics and costs, achievements, dictionary and cleanup rules; deleting or starring a dictation carries
  over too. Vito finds the usual sync folders, or you browse to one.
- 🔁 **Backup & restore** with automatic rolling backups.
- ⬆️ **Updates itself** — a new version is downloaded, checked against its published checksum and installed
  once you haven't dictated for a few minutes (the installer on Windows, the AppImage on Linux, the app on
  macOS). You can switch that off and just be told instead. The interface can also be updated between
  releases, with a signed update that is verified before it's used.
- 🎧 **Configurable media behavior** while dictating — do nothing, duck the audio, or auto pause/play.
- 🐧 **Linux-friendly** — Wayland and X11 (Linux Mint included); detects missing helpers and sets up or explains the hotkey for each desktop.

<p align="center">
  <img src="assets/marketing/app-status.png" alt="Vito's dashboard" width="88%">
</p>

---

## Download

> Vito is **cross-platform: Windows, Linux and macOS** — and there's a version that needs no install at all:
> **[vito.talk/app](https://vito.talk/app)**.

- **Windows** — grab `Vito-Setup-<version>.exe` from the [**Releases**](../../releases) page. Per-user install,
  no admin needed.
- **Linux** — two builds, and which one suits you depends on your desktop:

  | | **Flatpak** | **AppImage** |
  |---|---|---|
  | **Best for** | GNOME, KDE | everything else — wlroots compositors (niri, Sway, Hyprland), X11, minimal setups |
  | **Typing into other apps** | through the **RemoteDesktop portal** on GNOME and KDE; on niri, Sway or Hyprland after one line in the compositor's startup | always works — `wtype` on Wayland, built in on X11 |
  | **The pill** | not everywhere: the sandbox can't install the GNOME extension or reach X11 | everywhere |
  | **Updates** | `flatpak update`, like any other app | Vito replaces the AppImage itself |
  | **Setup** | none | none |

  **In doubt, take the AppImage** — it always works, and it keeps itself up to date. The Flatpak fits in with
  the rest of your Flatpak apps, but the sandbox types by itself only where the RemoteDesktop portal exists, and
it can't show the pill on every desktop. Without
  one it puts the result on the clipboard for you to paste, and the Linux settings show the one line for your
  compositor's startup that lets it type after all.

  **Flatpak** (GNOME, KDE):

  ```sh
  flatpak install --user https://vinceecniv.github.io/Vito/vito.flatpakref
  ```

  **AppImage** (anything): download `Vito-<version>.AppImage` from [**Releases**](../../releases), make it
  executable, and run it.

  Either way there is nothing to configure first: where the portals are available Vito asks the desktop for
  its hotkey and for permission to type, and you confirm once. See [`docs/flatpak.md`](docs/flatpak.md) and
  [`docs/linux-portals.md`](docs/linux-portals.md).
- **macOS** — download `Vito-<version>.dmg` from [**Releases**](../../releases) and drag Vito to Applications.
  Universal (Apple Silicon and Intel), macOS 11 or newer. Vito lives in the menu bar, not the Dock.

  Two one-time steps, because the build is **not signed with an Apple Developer certificate**:
  open it with **right-click → Open** (or **System Settings → Privacy & Security → Open Anyway**), then
  grant **Microphone** and **Accessibility** there. Without the microphone Vito records silence; without
  accessibility there is no hotkey and no pasting into other apps.

  <details>
  <summary>The ⌛ next to Vito's name, and permissions that reset</summary>

  <br>

  Finder shows a small ⌛ beside Vito. That is macOS reporting the app has not been through notarisation —
  not that something is still copying, and not something approving the app clears. It is cosmetic, and it
  stays until the app is notarised.

  Permissions survive updates. They do *not* survive rebuilding Vito yourself without the signing
  certificate: macOS then ties the grant to that exact binary, and the switch still shows as *on* while
  Vito reports the permission as missing. Select Vito in the list, remove it with **−**, and let Vito ask
  again.

  </details>

After installing, open Vito, pick a speech-to-text engine — paste an API key, or install one of the local
ones — pick your dictation key (Caps Lock is one click), and start talking. Tried it in the browser first? Open
[vito.talk/app](https://vito.talk/app) once more: it finds the app and offers to move your dictations over.

### Uninstalling

Vito keeps your settings, API keys, dictionary, history and recordings in your user profile, apart from the
program itself. Remove those too only if you won't be coming back — or make a backup first (Settings →
Backup).

- **Windows** — **Settings → Apps → Installed apps → Vito → Uninstall** (or *Add or remove programs*). The
  uninstaller stops Vito, removes the login entry and asks whether to delete your data as well; it keeps it
  unless you say yes. By hand that is `%APPDATA%\vito` and `%LOCALAPPDATA%\vito`.
- **Linux, Flatpak** —

  ```sh
  flatpak uninstall --user io.github.vinceecniv.vito
  flatpak uninstall --user --delete-data io.github.vinceecniv.vito   # also your data (~/.var/app/io.github.vinceecniv.vito)
  ```

- **Linux, AppImage** — quit Vito from the tray (or `vito quit`), run `./Vito-<version>.AppImage autostart off`,
  then delete the AppImage. What it wrote beside it:

  ```sh
  rm -f ~/.config/autostart/vito.desktop ~/.local/share/applications/vito.desktop
  rm -f ~/.local/share/icons/hicolor/512x512/apps/vito-*.png
  rm -rf ~/.local/share/gnome-shell/extensions/vito-pill@vito.talk   # GNOME only
  rm -rf ~/.config/vito ~/.cache/vito                                # your data
  ```

  If you let Vito turn Caps Lock into your dictation key, it set the XKB option `caps:menu` in your desktop's
  keyboard settings (GNOME, KDE, Cinnamon) or a marked block in niri's `config.kdl` (between `// Vito: Caps
  Lock` and `// Vito: end`) — switch it off in Settings → Activation before uninstalling, or remove it there
  by hand.
- **macOS** — quit Vito from the menu bar, then:

  ```sh
  rm -f ~/Library/LaunchAgents/io.github.vinceecniv.vito.plist
  rm -rf /Applications/Vito.app
  rm -rf ~/Library/Application\ Support/vito ~/Library/Caches/vito   # your data
  tccutil reset All io.github.vinceecniv.vito                       # the Microphone and Accessibility grants
  ```

- **Browser version** — clear the site data for vito.talk in your browser (in Chrome or Edge: the padlock in
  the address bar → *Site settings* → *Delete data*), and uninstall the installed web app if you added one.

---

## Build from source

Vito is one Go binary with an embedded web UI — no GUI toolkit, no build step for the front end.
It uses cgo (miniaudio), so you build natively per platform with a C compiler available.

```sh
go build -o vito ./cmd/vito
```

<details>
<summary><b>Windows build details</b></summary>

<br>

cgo needs a C compiler (mingw-w64):

```powershell
winget install --id BrechtSanders.WinLibs.POSIX.UCRT   # mingw-w64, no admin
# open a fresh shell so gcc is on PATH, then from the repo root:
pwsh -File packaging/build-windows.ps1                  # -> vito.exe
```

To build the installer (calendar-versioned `year.month`):

```powershell
pwsh -File packaging/build-installer.ps1                # next free number this month
pwsh -File packaging/build-installer.ps1 -Version 2026.7.2 -Tag
```

</details>

<details>
<summary><b>Linux dependencies & setup</b></summary>

<br>

Text delivery picks the first route that works, so what you need depends on your desktop. On GNOME and KDE
the **RemoteDesktop portal** handles it and there is nothing to install. On **X11** Vito does it all itself
(the hotkey, typing and the clipboard), with no helper tools. Elsewhere Vito uses **wtype**, and `ydotool`
remains selectable as a last resort — the only route that still wants a daemon and a udev rule for
`/dev/uinput`. Clipboard-only mode always works.

Runtime helpers (miniaudio dlopens ALSA/PulseAudio, so there's no link-time audio dependency):

- **PipeWire / PulseAudio** — audio capture/playback.
- **wl-clipboard** (`wl-copy`/`wl-paste`) — clipboard.
- **wtype** — the paste keystroke where the portal is unavailable (niri, wlroots).
- **ydotool + ydotoold** (optional) — the older injection route, as a last resort.
- **libnotify** (`notify-send`) — state notifications.
- **pactl** (optional) — duck media while dictating; pausing goes over MPRIS and needs nothing installed.

```sh
sudo dnf install wl-clipboard wtype libnotify pulseaudio-utils   # Fedora
```

Build the AppImage:

```sh
bash packaging/build-appimage.sh 2026.7                       # from Linux
pwsh -File packaging/build-appimage.ps1 -Version 2026.7       # from Windows, via Docker
```

Build the Flatpak (manifest in `packaging/flatpak/`, published to a self-hosted repository by
`.github/workflows/flatpak.yml` on every release tag):

```sh
flatpak-builder --user --install build packaging/flatpak/io.github.vinceecniv.vito.yml
```

The settings page checks for the helpers above, reports which delivery route is actually in use, and gives
per-desktop instructions for binding the hotkey. Background on the portals and the sandbox:
[`docs/linux-portals.md`](docs/linux-portals.md) and [`docs/flatpak.md`](docs/flatpak.md).

</details>

<details>
<summary><b>macOS build details</b></summary>

<br>

Nothing to install beyond the Xcode Command Line Tools — audio goes through CoreAudio and text injection
through CoreGraphics, both part of macOS, so there are no external helpers like Linux needs:

```sh
xcode-select --install
bash packaging/make-signing-cert.sh       # once per machine, see below
bash packaging/build-macos.sh 2026.8      # -> dist/Vito-2026.8.dmg
```

That produces a universal `Vito.app` (arm64 + x86_64, merged with `lipo`) inside a DMG, with a `.sha256`
beside it. Must run on macOS: cgo needs the real SDK, and the icon, signature and disk image are made with
Apple's own tools (`sips`, `iconutil`, `codesign`, `hdiutil`).

Two things the bundle carries that the binary alone cannot:

- **`NSMicrophoneUsageDescription`** in `Info.plist`. Without it macOS denies the microphone outright
  rather than asking, and dictation silently records nothing.
- **`LSUIElement`**, which keeps Vito out of the Dock and the app switcher — it lives in the menu bar,
  like the tray icon elsewhere.

`make-signing-cert.sh` creates a self-signed code-signing certificate in your login keychain, which the
build uses when it is there and falls back to ad-hoc when it isn't. It is worth the one command: macOS
stores a permission grant as a *code signing requirement*, and signed ad-hoc that requirement is the exact
binary — so every rebuild quietly invalidates the user's Accessibility approval. Signed with a certificate
that stays put, the requirement is `identifier … and certificate root …` and the grant survives updates.
Sign every release with the same certificate, and never commit it. The script also asks once for your
login keychain password, to add codesign to the key's partition list — without that macOS interrupts every
build with a password prompt, twice over, once per architecture of the universal binary.

It is still not a Developer ID and still not notarised, so the right-click-to-open step and the ⌛ remain.
Only an Apple Developer ID plus `notarytool` removes those.

</details>

<details>
<summary><b>Configuration & hotkeys</b></summary>

<br>

First run creates `~/.config/vito/config.json` (chmod 600) with defaults and an auth token. Configure
everything from the **web UI at `http://127.0.0.1:4573`** while the daemon runs — changes apply to the next
dictation without a restart.

Settings → Activation opens with **your dictation key**: the key Vito listens to now, and the one-key option
for your system — [Caps Lock, or Fn on a Mac](#one-key-caps-lock-fn-on-a-mac) — one click away.

On **Windows, macOS and X11** you set the hotkey in the app itself. On macOS it needs the Accessibility
permission; until you grant it the settings page shows the hotkey as denied and says so. Fn is the default
on a Mac; set System Settings → Keyboard → *Press 🌐 key to* → *Do Nothing*, or macOS opens its own menu too.

**On Wayland the binding belongs to the desktop, not to Vito** — an application cannot grab a key for
itself, so it has to ask. Vito asks through the **GlobalShortcuts portal**: you confirm the shortcut once,
it then appears in your desktop's own keyboard settings, and Vito can send you straight there to change it.
Push-to-talk works too, because the portal reports the release as well as the press. This needs GNOME or
KDE; other compositors do not implement the portal yet.

Where the portal is unavailable, **bind a signal to a key in your compositor** instead. The signals are not
a lesser route — they cost nothing, launch no process, need no binary path (identical for a Flatpak, an
AppImage or a plain binary) and never wait for a squashfs mount, so they stay supported permanently:

- **GNOME / KDE:** Custom Shortcuts → command `pkill -USR2 -f 'vito serve'` (start/stop), and
  `pkill -USR1 -f 'vito serve'` (cancel).
- **niri** (`config.kdl`):
  ```kdl
  binds {
      Mod+D { spawn "pkill" "-USR2" "-f" "vito serve"; }
      Mod+Shift+D { spawn "pkill" "-USR1" "-f" "vito serve"; }
  }
  ```
  For Caps Lock, Vito adds `caps:menu` and a Menu binding whose press and release send `SIGRTMIN+1` and
  `+2` (hold to dictate, double-tap for hands-free) — from Settings → Activation, after asking.

`SIGUSR2` toggles a dictation, `SIGUSR1` cancels it (cleanup is the settings toggle, not a hotkey). On
**Windows and macOS** the daemon registers a global hotkey itself. Which route is actually in use, and the
exact commands per desktop, are shown in the app under Settings → Activation.

</details>

---

## Open source

Vito's full source is here for anyone to read, audit, and adapt.

It's released under the [**MIT License**](LICENSE). Use it, change it, build on it, ship it inside
something else, and yes — charge for it if you like. Keep the copyright notice; that's all it asks.

**Contributions are welcome.** Bug reports, ideas, translation fixes and pull requests — see
[CONTRIBUTING.md](CONTRIBUTING.md) for how to get a change merged. Forking is welcome too.

> The licence covers the code, **not** the name **Vito** or the waveform logo — a fork is welcome under a
> name and icon of its own.

---

## Code signing policy

Vito's Windows downloads are not code-signed yet; a certificate is being arranged. Until then, check a
download against the `.sha256` published beside it. This is the policy the signing will follow.

- **What will be signed:** the Windows program `vito.exe` and its installer `Vito-Setup-<version>.exe`, both built
  from this repository by the [Release workflow](.github/workflows/release.yml) on GitHub's runners. Nothing
  built elsewhere, and no third-party binaries, are signed. Every signed file carries the product name
  *Vito* and the release's version number.
- **Committers and reviewers:** [Vincent Blok](https://github.com/vinceecniv) — the maintainer; changes from
  anyone else arrive as pull requests and are reviewed before they are merged.
- **Approvers:** [Vincent Blok](https://github.com/vinceecniv) — every signing request will be approved by hand.
- **Privacy:** Vito sends your voice and text only to the services you configure. By itself it contacts
  GitHub and vito.talk for updates (off with *Check for updates*) and frankfurter.app for the dollar–euro
  rate while costs are shown in euros — never with text or audio. The installer shows this before it
  installs anything; the [privacy policy](https://vito.talk/privacy/) has what goes where in full.
- **System changes:** Start menu shortcuts, the `vito://` link handler, and start at sign-in only when
  ticked in the installer. The uninstaller removes all of them.
- **Uninstalling:** see [Uninstalling](#uninstalling).

All team members use multi-factor authentication for GitHub and for the signing service.

---

## Support Vito

Vito is free and always will be. If it saves you a subscription — or just some typing — you can say thanks:

<p align="center">
  <a href="https://ko-fi.com/vito_app"><img alt="Support on Ko-fi" src="https://img.shields.io/badge/☕%20Buy%20me%20a%20coffee-Ko--fi-FF6B5E?style=for-the-badge"></a>
</p>

---

<p align="center">
  <sub><b>Vito</b> — Voice In, Text Out · Speak anywhere, get clean text · Made with ❤️ and voice.</sub>
</p>
