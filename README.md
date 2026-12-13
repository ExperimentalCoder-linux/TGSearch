# TGSearch

A full-screen, terminal-first search workspace for Linux, built with Go, Bubble Tea v2, and Lip Gloss v2.

## Current status

**Stage 1 and Stage 2 are implemented on the development branch.** TGSearch runs in the terminal's alternate screen, so it uses the full terminal window and restores the normal shell screen when it exits.

Stage 2 connects the Search tab to the Brave Search Web API. AI answers, secure Secret Service credential storage, persistent search history, and settings are not implemented yet.

## Requirements

- Go 1.26 or newer
- A terminal with Unicode support
- An active Brave Search API plan and API key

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

## Run on Fish shell

The API key is requested without echoing it and is passed only to the TGSearch process. It is not written into the repository or a configuration file.

```fish
read -s -P "Brave Search API key: " BRAVE_API_KEY
echo
env BRAVE_API_KEY="$BRAVE_API_KEY" ./tgsearch
set -e BRAVE_API_KEY
```

To run directly from source, replace `./tgsearch` with:

```fish
env BRAVE_API_KEY="$BRAVE_API_KEY" go run ./cmd/tgsearch
```

Brave Search API keys are created in the [Brave Search API dashboard](https://api-dashboard.search.brave.com/).

## Controls

- Type: enter a search query
- Enter: submit a Brave Search request
- Tab / Right: next section
- Shift+Tab / Left: previous section
- Up / Down: select a result
- Ctrl+U: clear the query
- Ctrl+L: clear displayed results
- Esc / Ctrl+C: quit and restore the terminal

## Search behavior

- Uses Brave's Web Search endpoint.
- Requests up to 10 results per query.
- Requests English-language results for South Africa (`country=ZA`).
- Uses moderate SafeSearch.
- Rejects empty, overlong, or over-75-word queries.
- Applies a 15-second HTTP timeout and a 20-second UI request deadline.
- Does not fabricate results when credentials are missing or the API fails.

## Development stages

1. Full-screen terminal interface and navigation
2. Search provider interface and Brave Web Search integration
3. Linux Secret Service credential storage
4. AI provider integration
5. SQLite search history and settings
6. Packaging, accessibility, and broader automated tests

## Security

Stage 2 reads `BRAVE_API_KEY` from the process environment. TGSearch does not save it, add it to the request URL, or include it in error messages. For now, enter it at the hidden Fish prompt above rather than placing it directly in a shell command.

Stage 3 will replace this temporary environment-variable setup with Linux Secret Service integration. See [AUTHENTICATION.md](docs/AUTHENTICATION.md).

## License

MIT. See [LICENSE](LICENSE).
