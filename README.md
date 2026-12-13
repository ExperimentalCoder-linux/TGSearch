# TGSearch

A full-screen, terminal-first search workspace for Linux, built with Go, Bubble Tea v2, and Lip Gloss v2.

## Current status

Stages 1–3 are implemented on the development branch. TGSearch runs in the terminal's alternate screen, so it uses the full terminal window and restores the normal shell screen when it exits.

Search uses Google's Gemini API with its built-in Google Search grounding tool. A single Gemini API key powers grounded web research and the generated answer. TGSearch does not require a Brave API key.

The Gemini key is stored in the Linux desktop Secret Service through D-Bus. It is not saved to a project file or supplied through a persistent environment variable.

## Requirements

- Go 1.26 or newer
- A terminal with Unicode support
- GNOME Keyring or another Secret Service provider
- A Gemini API key from [Google AI Studio](https://aistudio.google.com/api-keys)

## Install on Arch Linux

```bash
sudo pacman -S go git gnome-keyring libsecret seahorse
```

GNOME Keyring provides the Secret Service D-Bus implementation; `libsecret` provides the `secret-tool` diagnostic utility and Seahorse provides a graphical keyring manager.

The gnome-keyring package includes systemd user service and socket units. SDDM normally integrates with GNOME Keyring's PAM module. If you use a different login route, consult the ArchWiki setup notes before changing PAM configuration.

Check the user service:

```bash
systemctl --user status gnome-keyring-daemon.service
```

If the service is not running, start it:

```bash
systemctl --user start gnome-keyring-daemon.service
```

If the default `login` keyring collection does not exist, open Seahorse and create a password keyring named `login`.

## Clone the development branch

This repository uses Git's SHA-256 object format. Tell Git to initialise the clone with that format:

```bash
git -c init.defaultObjectFormat=sha256 clone --branch stage-1-tui-foundation https://github.com/ExperimentalCoder-linux/TGSearch.git
cd TGSearch
```

The setting applies to this clone command only; it does not change the format of your other repositories.

## Build

```bash
go mod tidy
go build -o tgsearch ./cmd/tgsearch
```

## Get your Gemini API key

1. Open [Google AI Studio API Keys](https://aistudio.google.com/api-keys).
2. Sign in with your Google account.
3. Select **Create API key**.
4. Select an existing Google Cloud project or create one through AI Studio.
5. Copy the key and keep it private.

See Google's [Gemini API getting-started guide](https://ai.google.dev/gemini-api/docs/get-started).

## Save your key securely

Run:

```bash
./tgsearch auth set
```

TGSearch prompts for the key with terminal echo disabled, then stores it in Secret Service.

Check that a credential is available:

```bash
./tgsearch auth status
```

Start TGSearch:

```bash
./tgsearch
```

Remove the saved key from this device:

```bash
./tgsearch auth remove
```

Removing a local copy does not revoke the key at Google. Revoke or rotate it in [Google AI Studio](https://aistudio.google.com/api-keys) when needed.

## Search behavior

- Uses the Gemini Interactions API.
- Enables the built-in `google_search` tool.
- Uses the `gemini-3.8-flash` model.
- Requests a grounded answer and extracts URL citations from the response.
- Uses `store: false` for stateless interactions.
- Applies a 60-second HTTP timeout and a 75-second UI request deadline.
- Does not fabricate results when credentials are missing or the API fails.

Model availability, Google Search grounding, and usage costs depend on the Gemini API project and tier. Check [Gemini API pricing](https://ai.google.dev/gemini-api/docs/pricing).

## Controls

- Type: enter a search query
- Enter: search Google and ask Gemini
- Tab / Right: next section
- Shift+Tab / Left: previous section
- Up / Down: select a source
- Ctrl+U: clear the query
- Ctrl+L: clear the current response
- Esc / Ctrl+C: quit and restore the terminal

## Development stages

1. Full-screen terminal interface and navigation
2. Gemini API with Google Search grounding
3. Linux Secret Service credential storage and auth commands
4. Improved AI response controls and source navigation
5. SQLite search history and settings
6. Packaging, accessibility, and broader automated tests

## Security

- Credentials are stored in the user's Secret Service collection.
- The API key is read only when TGSearch starts and is sent in the `x-goog-api-key` HTTPS header.
- The key is never written to SQLite, config files, logs, request URLs, or source code.
- The auth command reads the key without terminal echo.
- Gemini requests set `store: false`; this disables server-side interaction history storage, but does not change Google's general API data processing terms.

See [AUTHENTICATION.md](docs/AUTHENTICATION.md) for the request and storage design.

## License

MIT. See [LICENSE](LICENSE).
