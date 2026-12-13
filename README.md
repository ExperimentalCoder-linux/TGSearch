# TGSearch

A full-screen, terminal-first search workspace for Linux, built with Go, Bubble Tea v2, and Lip Gloss v2.

## Current status

**Stages 1 and 2 are implemented on the development branch.** TGSearch runs in the terminal's alternate screen, so it uses the full terminal window and restores the normal shell screen when it exits.

Search uses Google's Gemini API with its built-in Google Search grounding tool. A single Gemini API key powers grounded web research and the generated answer. TGSearch does not require a Brave API key.

AI responses and their source citations are displayed in the terminal. Persistent credentials, search history, and settings are not implemented yet.

## Requirements

- Go 1.26 or newer
- A terminal with Unicode support
- A Gemini API key from [Google AI Studio](https://aistudio.google.com/api-keys)

## Clone the development branch

This repository uses Git's SHA-256 object format. Tell Git to initialise the clone with that format:

```bash
git -c init.defaultObjectFormat=sha256 clone --branch stage-1-tui-foundation https://github.com/ExperimentalCoder-linux/TGSearch.git
cd TGSearch
```

The setting applies to this clone command only; it does not change the format of your other repositories. Git documents `init.defaultObjectFormat` as the setting for new repositories.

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

Google's current getting-started guide explains key creation and API usage: [Gemini API quickstart](https://ai.google.dev/gemini-api/docs/get-started).

## Run on Fish shell

The key is requested without echoing it and is passed only to the TGSearch process. It is not written into the repository or a configuration file.

```fish
read -s -P "Gemini API key: " GEMINI_API_KEY
echo
env GEMINI_API_KEY="$GEMINI_API_KEY" ./tgsearch
set -e GEMINI_API_KEY
```

To run directly from source, replace `./tgsearch` with:

```fish
env GEMINI_API_KEY="$GEMINI_API_KEY" go run ./cmd/tgsearch
```

## Search behavior

- Uses the Gemini Interactions API.
- Enables the built-in `google_search` tool.
- Uses the `gemini-3.8-flash` model.
- Requests a grounded answer and extracts URL citations from the response.
- Uses `store: false` for stateless interactions.
- Applies a 60-second HTTP timeout and a 75-second UI request deadline.
- Does not fabricate results when credentials are missing or the API fails.

Google Search grounding usage, model availability, and rate limits depend on the Gemini API tier and model. Check [Gemini API pricing](https://ai.google.dev/gemini-api/docs/pricing) before using it heavily.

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
3. Linux Secret Service credential storage
4. Improved AI response controls and source navigation
5. SQLite search history and settings
6. Packaging, accessibility, and broader automated tests

## Security

Stage 2 reads `GEMINI_API_KEY` from the process environment. TGSearch does not save it, add it to the request URL, or include it in error messages. Use the hidden Fish prompt above rather than placing the key directly in a shell command.

The request sends the key in the `x-goog-api-key` HTTPS header and sets `store: false` on each interaction. Stage 3 will move local credential storage to Linux Secret Service. See [AUTHENTICATION.md](docs/AUTHENTICATION.md).

## License

MIT. See [LICENSE](LICENSE).
